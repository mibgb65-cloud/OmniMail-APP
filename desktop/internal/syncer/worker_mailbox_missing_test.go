package syncer

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func TestOrdinaryIMAPExpungedUIDsAdvanceAfterOneScopedSearch(t *testing.T) {
	for _, incremental := range []bool{false, true} {
		t.Run(fmt.Sprint(incremental), func(t *testing.T) {
			var dropped atomic.Bool
			var verifies atomic.Int32
			var dial imapReconnectFunc
			dial = newHistoryIMAP(t, 5, historyIMAPBehavior{
				fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
					uids, isUID := set.(imap.UIDSet)
					if isUID && len(opts.BodySection) > 0 && (uids.Contains(2) || uids.Contains(4)) && dropped.CompareAndSwap(false, true) {
						if err := expungeFixtureHistoryUIDs(dial, 2, 4); err != nil {
							return err
						}
					}
					return s.Fetch(w, set, opts)
				},
				search: func(_ *imapserver.Conn, criteria *imap.SearchCriteria) error {
					if dropped.Load() {
						verifies.Add(1)
						if len(criteria.UID) != 1 || criteria.UID[0].String() != "2:4" {
							return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "expected bounded UID range"}
						}
					}
					return nil
				},
			})
			w, sess, mb := newOrdinaryIMAPFixture(t, incremental, 5)
			added, ok := runOrdinaryIMAPFixture(t, w, sess, dial)
			got := readHistoryMailbox(t, sess, mb.ID)
			want := 3
			if incremental {
				want = 2
			}
			if !ok || got.LastUID != 5 || added != want || verifies.Load() != 1 || got.OldestUID != 1 {
				t.Fatalf("EXPUNGE 不应卡住游标：%+v added=%d ok=%v verifies=%d", got, added, ok, verifies.Load())
			}
		})
	}
}

func TestOrdinaryIMAPBodyFailuresAreBoundedAcrossCycles(t *testing.T) {
	for _, incremental := range []bool{false, true} {
		for _, empty := range []bool{false, true} {
			t.Run(fmt.Sprintf("incremental=%v/empty=%v", incremental, empty), func(t *testing.T) {
				var failures atomic.Int32
				dial := newOrdinaryPoisonIMAP(t, empty, &failures)
				w, sess, mb := newOrdinaryIMAPFixture(t, incremental, 5)
				initial := mb.LastUID
				for cycle := 1; cycle <= maxIMAPBodyFailureCycles; cycle++ {
					_, ok := runOrdinaryIMAPFixture(t, w, sess, dial)
					got := readHistoryMailbox(t, sess, mb.ID)
					if cycle < maxIMAPBodyFailureCycles {
						if ok || got.LastUID != initial || !w.consumeIMAPBodyRetry() {
							t.Fatalf("第 %d 轮不应提前越过：%+v", cycle, got)
						}
					} else if !ok || got.LastUID != 5 || w.consumeIMAPBodyRetry() {
						t.Fatalf("达到预算后应完成交接：%+v", got)
					}
				}
				before := failures.Load()
				if _, ok := runOrdinaryIMAPFixture(t, w, sess, dial); !ok || failures.Load() != before {
					t.Fatal("高水位推进后不应再拉取该邮件")
				}
				var logs int
				err := sess.DB.QueryRow(`SELECT COUNT(*) FROM sync_logs WHERE level='warn' AND stage='message-fetch-skip' AND message LIKE 'UID=3 %'`).Scan(&logs)
				if err != nil || logs != 1 {
					t.Fatalf("应有一条可定位的跳过告警：logs=%d err=%v", logs, err)
				}
			})
		}
	}
}

func newOrdinaryPoisonIMAP(t *testing.T, empty bool, failures *atomic.Int32) imapReconnectFunc {
	return newHistoryIMAP(t, 5, historyIMAPBehavior{fetch: func(_ *imapserver.Conn, writer *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if uids, ok := set.(imap.UIDSet); ok && len(opts.BodySection) > 0 && uids.Contains(3) {
			failures.Add(1)
			if !empty {
				return &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeCorruption, Text: "fixture corrupt"}
			}
			var others imap.UIDSet
			for _, uid := range []imap.UID{1, 2, 4, 5} {
				if uids.Contains(uid) {
					others.AddNum(uid)
				}
			}
			if len(others) != 0 {
				if err := s.Fetch(writer, others, opts); err != nil {
					return err
				}
			}
			msg := writer.CreateMessage(3)
			msg.WriteUID(3)
			if err := msg.WriteBodySection(opts.BodySection[0], 0).Close(); err != nil {
				return err
			}
			return msg.Close()
		}
		return s.Fetch(writer, set, opts)
	}})
}

func newOrdinaryIMAPFixture(t *testing.T, incremental bool, total uint32) (*SyncWorker, *profilemgr.Session, backfillMailboxRow) {
	t.Helper()
	sess, mb := newHistorySession(t, 1, total)
	last := 0
	if incremental {
		last = 1
	}
	mustHistoryExec(t, sess.DB, `UPDATE remote_mailboxes SET last_uid=? WHERE id=?`, last, mb.ID)
	return &SyncWorker{sess: sess, accountID: mb.AccountID}, sess, readHistoryMailbox(t, sess, mb.ID)
}

func runOrdinaryIMAPFixture(t *testing.T, w *SyncWorker, sess *profilemgr.Session, dial imapReconnectFunc) (int, bool) {
	t.Helper()
	cli := dialHistoryFixture(t, dial)
	acc := accounts.EmailAccountDTO{ID: w.accountID, Email: "qq@example.test"}
	boxes := []mailproto.DiscoveredMailbox{{RemoteName: "INBOX", LocalFolder: "inbox"}}
	added, synced, failed, _, conn := w.syncBoxesWithReconnect(sess.Ctx, cli, acc, boxes, dial, &syncMessageChanges{})
	closeIMAPQuietly(conn, true)
	return len(added), synced && !failed
}

func TestIMAPCanceledContextDoesNotDialReconnect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls int
	dial := func() (*imapclient.Client, error) {
		calls++
		return nil, errors.New("unexpected dial")
	}
	if _, _, err := reconnectAndSelectMailbox(ctx, nil, dial, "INBOX"); !errors.Is(err, context.Canceled) {
		t.Fatalf("重连入口应直接返回取消：%v", err)
	}
	if _, _, err := (syncMailboxOptions{Ctx: ctx, Reconnect: dial}).reconnectMailbox(nil, "INBOX"); !errors.Is(err, context.Canceled) {
		t.Fatalf("邮箱重连应直接返回取消：%v", err)
	}
	if calls != 0 || isConnectionLevelError(fmt.Errorf("wrapped: %w", context.Canceled)) {
		t.Fatalf("主动取消不应视为连接失败或触发拨号，calls=%d", calls)
	}
}

func TestOrdinaryIMAPCancelDuringFetchDoesNotReconnectOrLog(t *testing.T) {
	w, sess, _ := newOrdinaryIMAPFixture(t, false, 3)
	ctx, cancel := context.WithCancel(sess.Ctx)
	defer cancel()
	dial := newHistoryIMAP(t, 3, historyIMAPBehavior{fetch: func(c *imapserver.Conn, _ *imapserver.FetchWriter,
		_ imapserver.Session, _ imap.NumSet, _ *imap.FetchOptions) error {
		cancel()
		_ = c.NetConn().Close()
		return errors.New("fixture canceled during FETCH")
	}})
	cli := dialHistoryFixture(t, dial)
	var calls int
	reconnect := func() (*imapclient.Client, error) {
		calls++
		return nil, errors.New("canceled cycle tried to reconnect")
	}
	_, _, failed, _, final := w.syncBoxesWithReconnect(ctx, cli, accounts.EmailAccountDTO{ID: w.accountID},
		[]mailproto.DiscoveredMailbox{{RemoteName: "INBOX", LocalFolder: "inbox"}}, reconnect, &syncMessageChanges{})
	closeIMAPQuietly(final, true)
	var logs int
	err := sess.DB.QueryRow(`SELECT COUNT(*) FROM sync_logs WHERE stage IN ('reconnect','folder-sync','message-fetch')`).Scan(&logs)
	if ctx.Err() == nil || failed || calls != 0 || err != nil || logs != 0 {
		t.Fatalf("取消不应产生拨号或失败日志：failed=%v calls=%d logs=%d err=%v", failed, calls, logs, err)
	}
}
