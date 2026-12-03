package syncer

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/mailproto"
)

const maxIMAPBodyFailureCycles = 3
const maxIMAPBodyFailureUIDs = 32

type imapBodyFailures struct {
	validity       uint32
	counts         map[imap.UID]int
	next           map[imap.UID]int
	retry          bool
	highestSkipped uint32
}

func (w *SyncWorker) nextIMAPBodyFailures(mailbox string) *imapBodyFailures {
	if state := w.imapBodyFailures[mailbox]; state != nil {
		return state
	}
	return &imapBodyFailures{}
}

func (w *SyncWorker) keepIMAPBodyFailures(mailbox string, state *imapBodyFailures) {
	if len(state.counts) == 0 {
		delete(w.imapBodyFailures, mailbox)
		return
	}
	if w.imapBodyFailures == nil {
		w.imapBodyFailures = make(map[string]*imapBodyFailures)
	}
	w.imapBodyFailures[mailbox] = state
}

func (w *SyncWorker) consumeIMAPBodyRetry() bool {
	retry := false
	for _, state := range w.imapBodyFailures {
		retry = retry || state.retry
		state.retry = false
	}
	return retry
}

func (w *SyncWorker) pruneIMAPBodyFailures(boxes []mailproto.DiscoveredMailbox) {
	active := make(map[string]bool, len(boxes))
	for _, box := range boxes {
		if !box.NoSelect && box.LocalFolder != "custom" {
			active[box.RemoteName] = true
		}
	}
	for mailbox := range w.imapBodyFailures {
		if !active[mailbox] {
			delete(w.imapBodyFailures, mailbox)
		}
	}
}

func (s *imapBodyFailures) begin(validity uint32) {
	if s.validity != validity {
		s.validity, s.counts = validity, nil
	}
	s.next = make(map[imap.UID]int)
	s.retry = false
	s.highestSkipped = 0
}

func (s *imapBodyFailures) record(uid imap.UID) int {
	if n := s.next[uid]; n > 0 {
		return n
	}
	if len(s.next) >= maxIMAPBodyFailureUIDs {
		var largest imap.UID
		for prior := range s.next {
			largest = max(largest, prior)
		}
		if uid >= largest {
			return 0
		}
		delete(s.next, largest)
	}
	n := min(s.counts[uid]+1, maxIMAPBodyFailureCycles)
	s.next[uid] = n
	return n
}

var errIMAPNeedsBodyRetry = errors.New("部分邮件正文需要在下一轮普通同步重试")

func applyOrdinaryBodyBudget(db *sql.DB, opts syncMailboxOptions, account string, isolated []imap.UID, confirmed map[imap.UID]bool) error {
	if err := imapContextErr(opts.Ctx); err != nil {
		return err
	}
	s := opts.bodyFailures
	for _, uid := range isolated {
		if s != nil {
			s.record(uid)
		}
	}
	var firstErr error
	for _, uid := range isolated {
		if s == nil || s.next[uid] < maxIMAPBodyFailureCycles {
			if s != nil {
				s.retry = true
			}
			if firstErr == nil {
				firstErr = uidBodyError(uid, errIMAPNeedsBodyRetry)
			}
			continue
		}
		confirmed[uid] = true
		s.highestSkipped = max(s.highestSkipped, uint32(uid))
		AppendSyncLog(db, opts.ProfileDir, account, "IMAP", "warn", "message-fetch-skip", 0,
			fmt.Sprintf("UID=%d 连续 %d 轮确认单信正文不可用，普通同步已跳过该邮件", uid, maxIMAPBodyFailureCycles), "")
	}
	return firstErr
}
