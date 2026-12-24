package syncer

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestHistoryIMAPIsolatesRepeatFailureAndKeepsOlderMail(t *testing.T) {
	var blocked atomic.Bool
	blocked.Store(true)
	sess, mb := newHistorySession(t, 5, 5)
	dial := newHistoryIMAP(t, 5, historyIMAPBehavior{profile: sess, fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if ids, ok := set.(imap.UIDSet); ok && len(opts.BodySection) > 0 && ids.Contains(3) && blocked.Load() {
			_ = c.NetConn().Close()
			return errors.New("fixture disconnect")
		}
		return s.Fetch(w, set, opts)
	}})
	for round := 1; round <= 3; round++ {
		var step backfillStep
		err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, step.merge)
		mb = readHistoryMailbox(t, sess, mb.ID)
		if round < 3 && (err == nil || mb.Exhausted || mb.OldestUID != 4) {
			t.Fatalf("第 %d 轮提前跨过缺口：%+v %v", round, mb, err)
		}
		if round == 3 && (err != nil || !mb.Exhausted || mb.OldestUID != 1 || step.created != 2) {
			t.Fatalf("第三轮应继续回填：%+v %+v %v", mb, step, err)
		}
	}
	var count int
	if err := sess.DB.QueryRow("SELECT count(*) FROM imap_body_retries WHERE remote_uid=3 AND failures>=3").Scan(&count); err != nil || count != 1 {
		t.Fatalf("缺少待补拉记录：%d %v", count, err)
	}
	if err := storage.CheckpointAndClose(sess.DB); err != nil {
		t.Fatal(err)
	}
	db, err := storage.OpenProfileDB(sess.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	sess.DB = db
	if st := loadAccountFullSyncState(db, mb.AccountID); st.PendingBodies != 1 || st.toEventPayload().PendingBodies != 1 {
		t.Fatalf("重启后缺少补拉进度：%+v", st)
	}
	mustHistoryExec(t, sess.DB, "UPDATE imap_body_retries SET retry_at=1")
	worker := &SyncWorker{accountID: mb.AccountID, sess: sess}
	worker.retryPendingBody(sess.Ctx)
	var due int64
	if err := db.QueryRow("SELECT retry_at FROM imap_body_retries").Scan(&due); err != nil || due <= time.Now().UnixMilli() {
		t.Fatalf("补拉失败应退避：%d %v", due, err)
	}
	blocked.Store(false)
	mustHistoryExec(t, db, "UPDATE imap_body_retries SET retry_at=1")
	worker.retryPendingBody(sess.Ctx)
	worker.retryPendingBody(sess.Ctx)
	var pending int
	if err := sess.DB.QueryRow("SELECT count(*),(SELECT count(*) FROM imap_body_retries) FROM messages WHERE remote_uid=3").Scan(&count, &pending); err != nil || count != 1 || pending != 0 {
		t.Fatalf("应只补回一次并移除任务：%d %d %v", count, pending, err)
	}
	if st := loadAccountFullSyncState(db, mb.AccountID); st.PendingBodies != 0 {
		t.Fatalf("补拉进度未更新：%+v", st)
	}
	if got := readHistoryMailbox(t, sess, mb.ID); got != mb {
		t.Fatalf("补拉不应改写主游标：%+v", got)
	}
}

func TestHistorySingleTimeoutOnlyFetchesOnceAndChecksPeer(t *testing.T) {
	var targetRequests atomic.Int32
	dial := newHistoryIMAP(t, 4, historyIMAPBehavior{fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if ids, ok := set.(imap.UIDSet); ok && ids.Contains(3) && len(opts.BodySection) > 0 {
			targetRequests.Add(1)
			conn := c.NetConn()
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, err := conn.Read(make([]byte, 1))
			return err
		}
		return s.Fetch(w, set, opts)
	}})
	sess, mb := newHistorySession(t, 4, 4)
	opts := syncMailboxOptions{Ctx: sess.Ctx, Reconnect: dial, ExpectedUIDValidity: &mb.UIDValidity, singleBodyTimeout: 150 * time.Millisecond}
	folder := mailproto.DiscoveredMailbox{RemoteName: mb.RemoteName, LocalFolder: mb.LocalFolder}
	for round := 1; round <= 3; round++ {
		cli, _, err := opts.reconnectMailbox(nil, mb.RemoteName)
		if err != nil {
			t.Fatal(err)
		}
		_, oldest, cli, err := ingestIMAPHistoryChunk(cli, sess, nil, accounts.EmailAccountDTO{ID: mb.AccountID}, mb, folder, opts, []imap.UID{3})
		closeIMAPQuietly(cli, true)
		if (round < 3 && (oldest != 0 || err == nil)) || (round == 3 && (oldest != 3 || err != nil)) || targetRequests.Load() != int32(round) {
			t.Fatalf("第 %d 轮重复下载或错误推进，oldest=%d fetch=%d err=%v", round, oldest, targetRequests.Load(), err)
		}
	}
	var logs int
	if err := sess.DB.QueryRow(`SELECT COUNT(*) FROM sync_logs WHERE stage='message-fetch' AND duration_ms>0 AND detail LIKE '%已接收=%'`).Scan(&logs); err != nil || logs != 3 {
		t.Fatalf("超时日志不完整：%v %d", err, logs)
	}
	if err := changeMailboxValidity(sess.Ctx, sess.DB, mb, mb.UIDValidity+1, 4, nil); err != nil {
		t.Fatal(err)
	}
	var pending int
	if err := sess.DB.QueryRow("SELECT COUNT(*) FROM imap_body_retries").Scan(&pending); err != nil || pending != 0 {
		t.Fatalf("UIDVALIDITY 变化应清除旧任务：%v", err)
	}
	if _, err := recordBodyFailure(sess.DB, opts, mb.ID, 3, 3); !errors.Is(err, errBackfillMailboxChanged) {
		t.Fatalf("旧会话写入成功：%v", err)
	}
	ctx, cancel := context.WithCancel(sess.Ctx)
	cancel()
	opts.Ctx = ctx
	if _, err := recordBodyFailure(sess.DB, opts, mb.ID, 3, 3); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消后仍写入：%v", err)
	}
}
