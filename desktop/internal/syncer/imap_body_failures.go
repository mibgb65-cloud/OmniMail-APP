package syncer

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/emersion/go-imap/v2"
)

const maxIMAPBodyFailureCycles = 3

type imapBodyFailures struct {
	validity uint32
	counts   map[imap.UID]int
	next     map[imap.UID]int
	retry    bool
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

func (s *imapBodyFailures) begin(validity uint32) {
	if s.validity != validity {
		s.validity, s.counts = validity, nil
	}
	s.next = make(map[imap.UID]int)
	s.retry = false
}

func (s *imapBodyFailures) maySkip(db *sql.DB, opts syncMailboxOptions, account string, uid imap.UID, err error) bool {
	if !isSkippableBodyError(err) || imapContextErr(opts.Ctx) != nil {
		return false
	}
	n, seen := s.next[uid]
	if !seen {
		n = min(s.counts[uid]+1, maxIMAPBodyFailureCycles)
		s.next[uid] = n
		if n == maxIMAPBodyFailureCycles {
			AppendSyncLog(db, opts.ProfileDir, account, "IMAP", "warn", "message-fetch-skip", 0,
				fmt.Sprintf("UID=%d 连续 %d 轮无法拉取正文，普通同步已跳过该邮件", uid, n), "")
		}
	}
	s.retry = s.retry || n < maxIMAPBodyFailureCycles
	return n >= maxIMAPBodyFailureCycles
}

var errIMAPNeedsBodyRetry = errors.New("部分邮件正文需要在下一轮普通同步重试")

func isSkippableBodyError(err error) bool {
	if errors.Is(err, errIMAPEmptyBody) {
		return true
	}
	var status *imap.Error
	if !errors.As(err, &status) || !imapRejectedCommand(err) {
		return false
	}
	// 权限、认证及临时服务错误未证明是单信问题，不能消耗跳过预算。
	switch status.Code {
	case "", imap.ResponseCodeCorruption, imap.ResponseCodeParse:
		return true
	default:
		return false
	}
}
