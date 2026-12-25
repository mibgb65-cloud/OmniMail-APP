package syncer

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

func TestIMAPInboxPublishesCommittedBatchBeforeNextFetch(t *testing.T) {
	const total = 3 * syncBatchSize
	dir, db := openTestQQDB(t)
	sess := &profilemgr.Session{Ctx: t.Context(), DB: db, Blobs: storage.NewBlobStore(dir), ProfileDir: dir}
	var bodyFetches atomic.Int32
	dial := newHistoryIMAP(t, total, historyIMAPBehavior{profile: sess, fetch: func(_ *imapserver.Conn,
		writer *imapserver.FetchWriter, server imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if len(opts.BodySection) > 0 {
			bodyFetches.Add(1)
		}
		return server.Fetch(writer, set, opts)
	}})
	bus := events.NewBus()
	worker := SyncWorker{accountID: "acc-qq", ctx: sess.Ctx, sess: sess, bus: bus,
		dialIMAP: func(context.Context, mailproto.EndpointConfig, *imapclient.UnilateralDataHandler) (*imapclient.Client, error) {
			return dial()
		},
	}
	seen := make(map[string]bool)
	var first time.Duration
	var firstFetch, notifications int
	start := time.Now()
	bus.Subscribe(func(name string, payload any) {
		if name != events.MailDelta {
			return
		}
		delta := payload.(events.MailDeltaPayload)
		if len(delta.AddedIDs) == 0 {
			t.Error("纯新增轮次不应额外刷新列表")
			return
		}
		notifications++
		if notifications == 1 {
			first = time.Since(start)
			firstFetch = int(bodyFetches.Load())
		}
		for _, id := range delta.AddedIDs {
			if seen[id] {
				t.Errorf("重复发布新增邮件 %s", id)
			}
			seen[id] = true
		}
		var committed int
		if err := db.QueryRow("SELECT COUNT(*) FROM messages WHERE body_text <> ''").Scan(&committed); err != nil || committed != len(seen) {
			t.Errorf("已提交正文 %d，已发布 %d，错误 %v", committed, len(seen), err)
		}
		if delta.FolderCounts["inbox"] != committed {
			t.Errorf("收件箱未读数 %d，已提交 %d", delta.FolderCounts["inbox"], committed)
		}
	})
	if err := worker.runOneSyncCycle(); err != nil {
		t.Fatal(err)
	}
	t.Logf("首批事件 %v，整轮 %v，事件 %d 次", first, time.Since(start), notifications)
	mb := readHistoryMailbox(t, sess, "acc-qq:INBOX")
	if firstFetch != 1 || len(seen) != total || mb.LastUID != total || mb.OldestUID != 1 {
		t.Fatalf("首次事件发生在第 %d 批，新增 %d 封，UID 范围 %d 至 %d", firstFetch, len(seen), mb.OldestUID, mb.LastUID)
	}
}

func TestIMAPSmallIncrementalDiscovery(t *testing.T) {
	for _, tc := range []struct {
		name                                 string
		total, added, searches, sizeRequests int
	}{
		{"single", 2, 1, 0, 1},
		{"full-batch", 1 + syncBatchSize, syncBatchSize, 0, 1},
		{"larger", 2 + syncBatchSize, 1 + syncBatchSize, 1, 1},
		{"expunged", 4, 2, 1, 1},
		{"incomplete", 4, 3, 1, 2},
		{"rejected", 4, 3, 1, 2},
		{"disconnect", 4, 3, 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			worker, sess, mb := newOrdinaryIMAPFixture(t, true, uint32(tc.total))
			worker.ctx = sess.Ctx
			sess.Blobs = storage.NewBlobStore(sess.ProfileDir)
			var sizes, searches atomic.Int32
			dial := newHistoryIMAP(t, tc.total, historyIMAPBehavior{
				profile: sess,
				search: func(_ *imapserver.Conn, _ *imap.SearchCriteria) error {
					searches.Add(1)
					return nil
				},
				fetch: func(c *imapserver.Conn, writer *imapserver.FetchWriter, server imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
					if opts.RFC822Size && len(opts.BodySection) == 0 && sizes.Add(1) == 1 {
						switch tc.name {
						case "incomplete":
							set = imap.UIDSetNum(2, 4)
						case "rejected":
							return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "fixture"}
						case "disconnect":
							return c.NetConn().Close()
						}
					}
					return server.Fetch(writer, set, opts)
				},
			})
			if tc.name == "expunged" {
				if err := expungeFixtureHistoryUIDs(dial, 3); err != nil {
					t.Fatal(err)
				}
			}
			worker.dialIMAP = func(context.Context, mailproto.EndpointConfig, *imapclient.UnilateralDataHandler) (*imapclient.Client, error) {
				return dial()
			}
			bus, deltas := recordMailDeltas()
			worker.bus = bus
			if err := worker.runSyncCycleWithMode(triggerModeInboxOnly, "idle"); err != nil {
				t.Fatal(err)
			}
			if int(searches.Load()) != tc.searches || int(sizes.Load()) != tc.sizeRequests {
				t.Fatalf("SEARCH %d 次，大小查询 %d 次", searches.Load(), sizes.Load())
			}
			var added int
			for _, delta := range *deltas {
				added += len(delta.AddedIDs)
			}
			last := readHistoryMailbox(t, sess, mb.ID).LastUID
			if added != tc.added || int(last) != tc.total || (tc.added <= syncBatchSize && len(*deltas) != 1) {
				t.Fatalf("新增 %d，事件 %d，游标 %d", added, len(*deltas), last)
			}
		})
	}
}
