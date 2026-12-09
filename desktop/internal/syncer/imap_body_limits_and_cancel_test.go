package syncer

import (
	"context"
	"errors"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
)

func TestIMAPBodyFailureBudgetKeepsOnlyLowest32UIDs(t *testing.T) {
	s := &imapBodyFailures{}
	s.begin(1)
	for uid := imap.UID(100); uid > 0; uid-- {
		s.record(uid)
		if len(s.next) > 32 {
			t.Fatalf("容量越界：%d", len(s.next))
		}
	}
	for uid := imap.UID(1); uid <= 32; uid++ {
		if s.next[uid] != 1 {
			t.Fatalf("未保留阻塞前缀 UID %d", uid)
		}
	}
	s.counts = s.next
	s.begin(1)
	var isolated []imap.UID
	for uid := imap.UID(33); uid > 0; uid-- {
		isolated = append(isolated, uid)
	}
	s.counts[33] = 2
	confirmed := map[imap.UID]bool{}
	err := applyOrdinaryBodyBudget(nil, syncMailboxOptions{bodyFailures: s}, "", isolated, confirmed)
	if err == nil || confirmed[33] || len(confirmed) != 0 || len(s.next) != 32 {
		t.Fatalf("状态淘汰不等于确认该 UID：%v %+v", err, confirmed)
	}
}

func TestIMAPBodyFailurePruneUsesSuccessfulFullListOnly(t *testing.T) {
	w, sess, _ := newOrdinaryIMAPFixture(t, true, 2)
	w.imapBodyFailures = map[string]*imapBodyFailures{"INBOX": {}, "Deleted": {}}
	cli := dialHistoryFixture(t, newHistoryIMAP(t, 2, historyIMAPBehavior{}))
	if _, err := w.resolveCycleMailboxes(sess.Ctx, cli, triggerModeInboxOnly); err != nil || len(w.imapBodyFailures) != 2 {
		t.Fatalf("仅收件箱唤醒不能清理未查询邮箱：%v", err)
	}
	if _, err := w.resolveCycleMailboxes(sess.Ctx, cli, triggerModeFull); err != nil ||
		len(w.imapBodyFailures) != 1 || w.imapBodyFailures["INBOX"] == nil {
		t.Fatalf("完整 LIST 后应仅保留有效邮箱：%v", err)
	}
	w.imapBodyFailures["NoSelect"] = &imapBodyFailures{}
	w.pruneIMAPBodyFailures([]mailproto.DiscoveredMailbox{{RemoteName: "INBOX", LocalFolder: "inbox"}, {RemoteName: "NoSelect", NoSelect: true}})
	if len(w.imapBodyFailures) != 1 {
		t.Fatal("不可同步的邮箱也应从失败状态清理")
	}
}

func TestOrdinaryIMAPCancelDuringFlagsDoesNotReconnectOrLog(t *testing.T) {
	w, sess, mb := newOrdinaryIMAPFixture(t, true, 3)
	mustHistoryExec(t, sess.DB, `INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('flags','acc-qq','Flags',1)`)
	mustHistoryExec(t, sess.DB, `INSERT INTO messages(id,account_id,thread_id,remote_mailbox_id,remote_uid,folder,sender_email,subject,sent_at,received_at)
		VALUES ('flags-msg','acc-qq','flags',?,1,'inbox','synthetic@example.test','Flags',1,1)`, mb.ID)
	ctx, cancel := context.WithCancel(sess.Ctx)
	defer cancel()
	dial := newHistoryIMAP(t, 3, historyIMAPBehavior{fetch: func(c *imapserver.Conn, writer *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if opts.Flags && len(opts.BodySection) == 0 {
			cancel()
			_ = c.NetConn().Close()
			return errors.New("fixture canceled during flags")
		}
		return s.Fetch(writer, set, opts)
	}})
	cli := dialHistoryFixture(t, dial)
	var dials int
	reconnect := func() (*imapclient.Client, error) {
		dials++
		return nil, errors.New("unexpected reconnect")
	}
	acc := accounts.EmailAccountDTO{ID: w.accountID, Email: "qq@example.test"}
	_, _, failed, _, final := w.syncBoxesWithReconnect(ctx, cli, acc,
		[]mailproto.DiscoveredMailbox{{RemoteName: "INBOX", LocalFolder: "inbox"}}, reconnect, &syncMessageChanges{})
	closeIMAPQuietly(final, true)
	var warnings int
	err := sess.DB.QueryRow(`SELECT COUNT(*) FROM sync_logs WHERE stage IN ('flags-sync','reconnect','folder-sync')`).Scan(&warnings)
	if !errors.Is(ctx.Err(), context.Canceled) || dials != 0 || warnings != 0 || err != nil || failed {
		t.Fatalf("主动取消应安静退出 FLAGS：dials=%d warnings=%d failed=%v err=%v", dials, warnings, failed, err)
	}
}

func TestOrdinaryIMAPDoesNotSpendBudgetOnReconnectOrIngestFailure(t *testing.T) {
	for _, stopAtDial := range []bool{false, true} {
		w, sess, mb := newOrdinaryIMAPFixture(t, false, 5)
		base := newHistoryIMAP(t, 5, historyIMAPBehavior{fetch: func(c *imapserver.Conn, writer *imapserver.FetchWriter,
			s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
			if uids, ok := set.(imap.UIDSet); ok && uids.Contains(3) && len(opts.BodySection) != 0 {
				if stopAtDial {
					_ = c.NetConn().Close()
					return errors.New("fixture disconnect")
				}
				return &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeCorruption}
			}
			return s.Fetch(writer, set, opts)
		}})
		if !stopAtDial {
			mustHistoryExec(t, sess.DB, `CREATE TRIGGER cannot_ingest BEFORE INSERT ON messages
				BEGIN SELECT RAISE(ABORT,'synthetic storage failure'); END`)
		}
		for range 3 {
			var calls int
			dial := func() (*imapclient.Client, error) {
				calls++
				if stopAtDial && calls > 1 {
					return nil, errors.New("fixture refuses reconnect")
				}
				return base()
			}
			_, ok := runOrdinaryIMAPFixture(t, w, sess, dial)
			if got := readHistoryMailbox(t, sess, mb.ID); ok || got.LastUID != 0 || got.Exhausted || len(w.imapBodyFailures) > 0 {
				t.Fatalf("重连或 SQLite 失败不得消耗跳过预算：%+v", got)
			}
		}
	}
}

func TestOrdinaryIMAPIsolatesLoneIncrementalTargetWithDifferentUID(t *testing.T) {
	w, sess, mb := newOrdinaryIMAPFixture(t, true, 3)
	mustHistoryExec(t, sess.DB, `UPDATE remote_mailboxes SET last_uid=2 WHERE id=?`, mb.ID)
	dial := newHistoryIMAP(t, 3, historyIMAPBehavior{fetch: func(c *imapserver.Conn, writer *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if uids, ok := set.(imap.UIDSet); ok && uids.Contains(3) && len(opts.BodySection) > 0 {
			_ = c.NetConn().Close()
			return errors.New("fixture closes only for the latest UID")
		}
		return s.Fetch(writer, set, opts)
	}})
	for cycle := 1; cycle <= 3; cycle++ {
		added, ok := runOrdinaryIMAPFixture(t, w, sess, dial)
		got := readHistoryMailbox(t, sess, mb.ID)
		want := uint32(2)
		if cycle == 3 {
			want = 3
		}
		if ok != (cycle == 3) || got.LastUID != want || got.Exhausted || added != 0 {
			t.Fatalf("对照邮件只提供隔离证据，不应入库或提前推进：%+v", got)
		}
	}
}
