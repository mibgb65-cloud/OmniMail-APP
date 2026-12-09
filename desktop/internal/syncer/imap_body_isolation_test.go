package syncer

import (
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
)

func TestOrdinaryIMAPIsolatesSingleUIDConnectionFault(t *testing.T) {
	for _, incremental := range []bool{false, true} {
		for _, fault := range []string{"断连", "单封超时", "通用拒绝"} {
			t.Run(fmt.Sprintf("增量=%v/%s", incremental, fault), func(t *testing.T) {
				var singles, dials atomic.Int32
				base := isolatedConnectionIMAP(t, fault, &singles)
				dial := func() (*imapclient.Client, error) {
					dials.Add(1)
					return base()
				}
				w, sess, mb := newOrdinaryIMAPFixture(t, incremental, 5)
				if incremental {
					// 已耗尽过的邮箱出现新的未入库 UID 时，也要重新开放历史缺口。
					mustHistoryExec(t, sess.DB, `UPDATE remote_mailboxes SET history_exhausted=1 WHERE id=?`, mb.ID)
				}
				w.singleBodyTimeout = 150 * time.Millisecond
				for cycle := 1; cycle <= 3; cycle++ {
					_, ok := runOrdinaryIMAPFixture(t, w, sess, dial)
					got := readHistoryMailbox(t, sess, mb.ID)
					if cycle < 3 {
						if ok || got.LastUID != mb.LastUID || got.Exhausted != incremental || !w.consumeIMAPBodyRetry() {
							t.Fatalf("第 %d 轮提前越过未确认游标：%+v", cycle, got)
						}
					} else if !ok || got.LastUID != 5 || got.Exhausted || got.OldestUID != 4 {
						t.Fatalf("第三轮应交接但保留历史缺口：%+v ok=%v", got, ok)
					}
				}
				before := singles.Load()
				if _, ok := runOrdinaryIMAPFixture(t, w, sess, dial); !ok || singles.Load() != before || before != 3 || dials.Load() < 7 {
					t.Fatalf("未按轮次隔离/恢复：单封=%d，拨号=%d", singles.Load(), dials.Load())
				}
				var warnings int
				err := sess.DB.QueryRow(`SELECT COUNT(*) FROM sync_logs WHERE stage='message-fetch-skip' AND message LIKE 'UID=3 %'`).Scan(&warnings)
				if err != nil || warnings != 1 {
					t.Fatalf("隔离跳过应记录一次告警：%d %v", warnings, err)
				}
			})
		}
	}
}

func isolatedConnectionIMAP(t *testing.T, fault string, singles *atomic.Int32) imapReconnectFunc {
	t.Helper()
	return newHistoryIMAP(t, 5, historyIMAPBehavior{fetch: func(c *imapserver.Conn, writer *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		uids, ok := set.(imap.UIDSet)
		if !ok || !uids.Contains(3) || len(opts.BodySection) == 0 {
			return s.Fetch(writer, set, opts)
		}
		if uids.String() != "3" {
			return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "fixture requires single-body fetch"}
		}
		singles.Add(1)
		switch fault {
		case "单封超时":
			// 等客户端真正触发命令超时并关闭连接，不依赖固定 sleep。
			conn := c.NetConn()
			_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
			var data [1]byte
			_, err := conn.Read(data[:])
			return err
		case "通用拒绝":
			return &imap.Error{Type: imap.StatusResponseTypeNo, Text: "single fixture mail refused"}
		default:
			_ = c.NetConn().Close()
			return errors.New("fixture closed for UID 3")
		}
	}})
}

func TestOrdinaryIMAPGatewayRefusalNeverSkipsExistingMail(t *testing.T) {
	for _, status := range []imap.StatusResponseType{imap.StatusResponseTypeNo, imap.StatusResponseTypeBad} {
		for _, incremental := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/增量=%v", status, incremental), func(t *testing.T) {
				dial := newHistoryIMAP(t, 5, historyIMAPBehavior{fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter,
					s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
					if len(opts.BodySection) != 0 {
						return &imap.Error{Type: status, Text: "fixture gateway refuses all bodies"}
					}
					return s.Fetch(w, set, opts)
				}})
				w, sess, mb := newOrdinaryIMAPFixture(t, incremental, 5)
				for range 3 {
					_, ok := runOrdinaryIMAPFixture(t, w, sess, dial)
					got := readHistoryMailbox(t, sess, mb.ID)
					if ok || got.LastUID != mb.LastUID || got.Exhausted || len(w.imapBodyFailures) != 0 {
						t.Fatalf("服务级拒绝被误归因为单信：%+v", got)
					}
				}
			})
		}
	}
}

func TestHistoryIMAPNonexistentAndCorruptionStillRequireAbsence(t *testing.T) {
	for _, code := range []imap.ResponseCode{imap.ResponseCodeNonExistent, imap.ResponseCodeCorruption} {
		t.Run(string(code), func(t *testing.T) {
			dial := newHistoryIMAP(t, 3, historyIMAPBehavior{fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter,
				s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
				if uids, ok := set.(imap.UIDSet); ok && uids.Contains(2) && len(opts.BodySection) > 0 {
					return &imap.Error{Type: imap.StatusResponseTypeNo, Code: code}
				}
				return s.Fetch(w, set, opts)
			}})
			sess, mb := newHistorySession(t, 3, 3)
			var step backfillStep
			err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, step.merge)
			if got := readHistoryMailbox(t, sess, mb.ID); err == nil || got.Exhausted || got.OldestUID != 3 || step.created != 0 {
				t.Fatalf("历史不应跳过仍列出的 UID：%+v step=%+v err=%v", got, step, err)
			}
		})
	}
}
