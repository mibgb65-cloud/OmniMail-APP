package syncer

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"omnimail/internal/accounts"
	"omnimail/internal/events"
	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func TestEmptyIMAPCycleKeepsStatusWithoutMailDelta(t *testing.T) {
	sess, bus, addr := setupSyncRetryFixture(t)
	db, countQueries := countSyncFolderQueries(t, sess.DB)
	session := &profilemgr.Session{DB: db, ProfileDir: sess.ProfileDir, Vault: sess.Vault}
	var deltas, statuses, progress int
	bus.Subscribe(func(name string, _ any) {
		switch name {
		case events.MailDelta:
			deltas++
		case events.AccountStatus:
			statuses++
		case events.SyncProgress:
			progress++
		}
	})
	w := SyncWorker{accountID: "acc-yandex", sess: session, bus: bus, ctx: t.Context(),
		dialIMAP: func(_ context.Context, _ mailproto.EndpointConfig, _ *imapclient.UnilateralDataHandler) (*imapclient.Client, error) {
			return dialMemIMAP(addr)
		},
	}
	if err := w.runOneSyncCycle(); err != nil {
		t.Fatal(err)
	}
	if deltas != 0 || countQueries.Load() != 0 || statuses == 0 || progress == 0 {
		t.Fatalf("空轮询：状态 %d，进度 %d，变更 %d，计数查询 %d", statuses, progress, deltas, countQueries.Load())
	}
}

func TestIMAPPollEmitsOnlyActualMessageChanges(t *testing.T) {
	mem := imapmemserver.New()
	user := imapmemserver.NewUser("qq", "pass")
	if err := user.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	const raw = "From: sender@example.test\r\nTo: qq@qq.com\r\nMessage-ID: <delta@example.test>\r\nSubject: fixture\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nDigest preview\r\n"
	if _, err := user.Append("INBOX", strings.NewReader(raw), &imap.AppendOptions{Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
	mem.AddUser(user)
	var forbid atomic.Bool
	var hits atomic.Int32
	cli, err := dialFixtureIMAP(startInterceptIMAP(t, mem, nil, &forbid, 1, &hits))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	_, original := openTestQQDB(t)
	db, countQueries := countSyncFolderQueries(t, original)
	bus, deltas := recordMailDeltas()
	acc := accounts.EmailAccountDTO{ID: "acc-qq", Email: "qq@qq.com"}
	w := SyncWorker{accountID: acc.ID, sess: &profilemgr.Session{DB: db}, bus: bus}
	boxes := []mailproto.DiscoveredMailbox{{RemoteName: "INBOX", LocalFolder: "inbox"}}
	poll := func() {
		t.Helper()
		var changes syncMessageChanges
		added, _, failed, errs, _ := w.syncBoxesWithReconnect(t.Context(), cli, acc, boxes, nil, &changes)
		if failed {
			t.Fatalf("同步失败：%v", errs)
		}
		emitSyncMailDelta(bus, db, events.MailDeltaPayload{
			AccountID: acc.ID, AddedIDs: added, UpdatedIDs: changes.updated, RemovedIDs: changes.removed,
		})
	}
	poll()
	if len(*deltas) != 1 || countQueries.Load() != 1 || len((*deltas)[0].AddedIDs) != 1 {
		t.Fatalf("首次同步应有一条新增事件：%+v", *deltas)
	}
	id := (*deltas)[0].AddedIDs[0]
	var preview string
	var version int
	if err := db.QueryRow(`SELECT chat_preview,digest_ver FROM message_chat_digest WHERE message_id=?`, id).
		Scan(&preview, &version); err != nil || preview != "Digest preview" || version != 1 {
		t.Fatalf("入库摘要：%q，版本 %d，错误 %v", preview, version, err)
	}
	poll()
	if len(*deltas) != 1 || countQueries.Load() != 1 {
		t.Fatal("无变更轮询不应通知或查计数")
	}
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	var set imap.UIDSet
	set.AddNum(1)
	if err := cli.Store(set, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagSeen, imap.FlagFlagged}}, nil).Close(); err != nil {
		t.Fatal(err)
	}
	poll()
	if len(*deltas) != 2 || countQueries.Load() != 2 {
		t.Fatalf("远端已读/星标变更未通知：%+v", *deltas)
	}
	last := (*deltas)[1]
	if len(last.UpdatedIDs) != 1 || last.UpdatedIDs[0] != id || last.FolderCounts["inbox"] != 0 || last.FolderCounts["starred"] != 1 {
		t.Fatalf("标志事件不符：%+v", last)
	}
	poll()
	if len(*deltas) != 2 || countQueries.Load() != 2 {
		t.Fatal("重复标志对账不应通知或查计数")
	}
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	if err := cli.Store(set, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close(); err != nil {
		t.Fatal(err)
	}
	if err := cli.Expunge().Close(); err != nil {
		t.Fatal(err)
	}
	poll()
	if len(*deltas) != 3 || countQueries.Load() != 3 || len((*deltas)[2].RemovedIDs) != 1 || (*deltas)[2].RemovedIDs[0] != id {
		t.Fatalf("远端删除未通知：%+v", *deltas)
	}
	poll()
	if len(*deltas) != 3 || countQueries.Load() != 3 {
		t.Fatal("重复删除对账不应通知或查计数")
	}
}

func TestJMAPUnchangedFlagsDoNotEmitDelta(t *testing.T) {
	db, countQueries := countSyncFolderQueries(t, unreadFixture(t, 1))
	if _, err := db.Exec(`UPDATE messages SET remote_msg_id='remote', remote_mailbox_id='a:in' WHERE id='1'`); err != nil {
		t.Fatal(err)
	}
	bus, deltas := recordMailDeltas()
	s := jmapSync{ctx: t.Context(), acc: accounts.EmailAccountDTO{ID: "a"},
		w:     &SyncWorker{sess: &profilemgr.Session{DB: db}, bus: bus},
		boxes: map[string]jmap.Mailbox{"in": {ID: "in", Role: "inbox"}},
	}
	e := jmap.Email{ID: "remote", MailboxIDs: map[string]bool{"in": true}}
	for i := 0; i < 3; i++ {
		if i > 0 {
			e.Keywords = map[string]bool{"$seen": true, "$flagged": true}
		}
		s.delta = events.MailDeltaPayload{AccountID: s.acc.ID}
		if err := s.applyPage(jmap.ChangePage{Updated: jmap.EmailList{List: []jmap.Email{e}}}); err != nil {
			t.Fatal(err)
		}
		s.emitDelta()
		if want := min(i, 1); len(*deltas) != want || countQueries.Load() != int64(want) {
			t.Fatalf("轮次 %d：事件 %d，计数查询 %d，期望各 %d", i, len(*deltas), countQueries.Load(), want)
		}
	}
	last := (*deltas)[0]
	if len(last.UpdatedIDs) != 1 || last.UpdatedIDs[0] != "1" || last.FolderCounts["starred"] != 1 {
		t.Fatalf("标志事件不符：%+v", last)
	}
}

func recordMailDeltas() (*events.Bus, *[]events.MailDeltaPayload) {
	bus := events.NewBus()
	var deltas []events.MailDeltaPayload
	bus.Subscribe(func(name string, payload any) {
		if name == events.MailDelta {
			deltas = append(deltas, payload.(events.MailDeltaPayload))
		}
	})
	return bus, &deltas
}
