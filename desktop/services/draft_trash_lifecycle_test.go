package services

import (
	"encoding/base64"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

// 1x1 透明 PNG，用于校验草稿内嵌图在永久删除/移除账户时的同步清理。
const tinyDraftPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="

func newDraftLifecycleFixture(t *testing.T) (*profilemgr.Session, *MailService, *ComposeService, *int) {
	t.Helper()
	boot := &aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}
	bus := events.NewBus()
	latestDraftDelta := -1
	bus.Subscribe(func(name string, payload any) {
		if name == events.MailDelta {
			if p, ok := payload.(events.MailDeltaPayload); ok && p.FolderCounts != nil {
				latestDraftDelta = p.FolderCounts["drafts"]
			}
		}
	})
	mgr := profilemgr.NewManager(boot, bus)
	t.Cleanup(func() { mgr.Close() })
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	_, err = sess.DB.Exec(`
		INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,is_default,created_at) VALUES
		('acc-a','主力邮箱','主力','a@example.test','imap','IMAP','password','localhost',993,'tls','localhost',465,'tls',1,1),
		('acc-b','备用邮箱','备用','b@example.test','imap','IMAP','password','localhost',993,'tls','localhost',465,'tls',0,2);`)
	if err != nil {
		t.Fatal(err)
	}
	sched := outbox.NewScheduler(nil, bus)
	return sess, NewMailService(mgr, bus, nil), NewComposeService(mgr, sched, bus), &latestDraftDelta
}

func assertDraftCountsConsistent(t *testing.T, mailSvc *MailService, scope string, want int) {
	t.Helper()
	fc, err := mailSvc.GetFolderCounts(scope)
	if err != nil {
		t.Fatalf("GetFolderCounts(%q): %v", scope, err)
	}
	q := search.MailSearchQuery{Folder: "drafts", Tab: "all"}
	if scope != "" {
		q.AccountIDs = []string{scope}
	}
	page, err := mailSvc.ListMessages(q)
	if err != nil {
		t.Fatalf("ListMessages(%q): %v", scope, err)
	}
	if fc.Counts["drafts"] != want || fc.Totals["drafts"] != want || page.TotalCount != want || len(page.Items) != want {
		t.Fatalf("作用域 %q 草稿不一致：counts=%d totals=%d listTotal=%d items=%d，期望 %d",
			scope, fc.Counts["drafts"], fc.Totals["drafts"], page.TotalCount, len(page.Items), want)
	}
}

func TestDraftMoveToTrashRestoreAndEmptyTrashLifecycle(t *testing.T) {
	sess, mailSvc, composeSvc, latestDelta := newDraftLifecycleFixture(t)
	assertDraftCountsConsistent(t, mailSvc, "", 0)

	draft, err := composeSvc.CreateDraft(outbox.CreateDraftRequest{
		Mode:       "new",
		AccountID:  "acc-a",
		PrefillTo:  []string{"peer@example.test"},
		PrefillBcc: []string{"secret@example.test"},
		Subject:    "唯一草稿",
		Body:       "草稿正文",
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}
	rawPNG, _ := base64.StdEncoding.DecodeString(tinyDraftPNG)
	if _, err := composeSvc.SaveDraftInlineImage(draft.ID, "dot.png", "image/png", base64.StdEncoding.EncodeToString(rawPNG)); err != nil {
		t.Fatalf("SaveDraftInlineImage: %v", err)
	}
	assertDraftCountsConsistent(t, mailSvc, "", 1)
	assertDraftCountsConsistent(t, mailSvc, "acc-a", 1)
	assertDraftCountsConsistent(t, mailSvc, "acc-b", 0)
	if *latestDelta != 1 {
		t.Fatalf("新建草稿后 MailDelta 草稿计数 = %d，期望 1", *latestDelta)
	}

	msgID := outbox.DraftMessageID(draft.ID)
	// Issue #118：将唯一草稿移至回收站后，统一与单账户草稿数均应立即归零，列表为空
	if err := mailSvc.MoveToFolder([]string{msgID}, "trash"); err != nil {
		t.Fatalf("MoveToFolder trash: %v", err)
	}
	assertDraftCountsConsistent(t, mailSvc, "", 0)
	assertDraftCountsConsistent(t, mailSvc, "acc-a", 0)
	if *latestDelta != 0 {
		t.Fatalf("移入回收站后 MailDelta 草稿计数 = %d，期望 0", *latestDelta)
	}
	trashPage, err := mailSvc.ListMessages(search.MailSearchQuery{Folder: "trash", Tab: "all"})
	if err != nil || trashPage.TotalCount != 1 {
		t.Fatalf("回收站应包含该草稿镜像邮件：total=%d err=%v", trashPage.TotalCount, err)
	}
	if active, err := composeSvc.ListDrafts(); err != nil || len(active) != 0 {
		t.Fatalf("移入回收站的草稿不应出现在活跃草稿列表：%+v (%v)", active, err)
	}
	if _, err := composeSvc.GetDraft(draft.ID); apperr.CodeOf(err) != apperr.CodeNotFound {
		t.Fatalf("移入回收站的草稿不应被 GetDraft 唤起，实际 err=%v", err)
	}

	// 从回收站移回草稿箱：应恢复草稿计数与完整草稿元数据（含密送等）
	if err := mailSvc.MoveToFolder([]string{msgID}, "drafts"); err != nil {
		t.Fatalf("MoveToFolder drafts: %v", err)
	}
	assertDraftCountsConsistent(t, mailSvc, "", 1)
	assertDraftCountsConsistent(t, mailSvc, "acc-a", 1)
	restored, err := composeSvc.GetDraft(draft.ID)
	if err != nil || len(restored.Bcc) != 1 || restored.Bcc[0] != "secret@example.test" {
		t.Fatalf("恢复回草稿箱后元数据丢失：%+v (%v)", restored, err)
	}

	// 再次移入回收站并清空回收站：drafts、draft_inline_images、messages、threads 均无孤儿残留
	if err := mailSvc.MoveToFolder([]string{msgID}, "trash"); err != nil {
		t.Fatal(err)
	}
	if err := mailSvc.EmptyTrash(); err != nil {
		t.Fatalf("EmptyTrash: %v", err)
	}
	assertDraftCountsConsistent(t, mailSvc, "", 0)
	var draftRows, inlineRows, msgRows, thrRows int
	_ = sess.DB.QueryRow(`SELECT (SELECT COUNT(1) FROM drafts), (SELECT COUNT(1) FROM draft_inline_images),
		(SELECT COUNT(1) FROM messages), (SELECT COUNT(1) FROM threads)`).Scan(&draftRows, &inlineRows, &msgRows, &thrRows)
	if draftRows != 0 || inlineRows != 0 || msgRows != 0 || thrRows != 0 {
		t.Fatalf("清空回收站后仍存在孤儿记录：drafts=%d inline=%d messages=%d threads=%d", draftRows, inlineRows, msgRows, thrRows)
	}
}

func TestDraftScheduledQueueAndAccountRemovalCounts(t *testing.T) {
	sess, mailSvc, composeSvc, _ := newDraftLifecycleFixture(t)
	draft, err := composeSvc.CreateDraft(outbox.CreateDraftRequest{
		Mode: "new", AccountID: "acc-a", PrefillTo: []string{"rcpt@example.test"}, Subject: "定时邮件", Body: "内容",
	})
	if err != nil {
		t.Fatal(err)
	}
	futureMs := time.Now().Add(2 * time.Hour).UnixMilli()
	draft.ScheduledAtUnixMs = futureMs
	if _, err = composeSvc.SaveDraft(draft); err != nil {
		t.Fatal(err)
	}
	reopened, err := composeSvc.GetDraft(draft.ID)
	if err != nil || reopened.ScheduledAt != time.UnixMilli(futureMs).Format("2006-01-02 15:04") {
		t.Fatalf("重新打开草稿时未显示定时时间: %v", err)
	}
	job, err := composeSvc.SendDraft(outbox.SendDraftRequest{DraftID: draft.ID, ScheduledAtUnixMs: futureMs})
	if err != nil {
		t.Fatalf("SendDraft scheduled: %v", err)
	}
	// 入队定时发送期间 drafts 表保留原记录供取消恢复，但草稿箱角标与列表必须为 0，scheduled 为 1
	assertDraftCountsConsistent(t, mailSvc, "", 0)
	fc, _ := mailSvc.GetFolderCounts("")
	if fc.Counts["scheduled"] != 1 {
		t.Fatalf("定时队列计数 = %d，期望 1", fc.Counts["scheduled"])
	}
	if err := composeSvc.CancelOutboxJob(job.MessageID); err != nil {
		t.Fatalf("CancelOutboxJob: %v", err)
	}
	assertDraftCountsConsistent(t, mailSvc, "", 1)
	restored, err := composeSvc.GetDraft(draft.ID)
	if err != nil || restored.ScheduledAt != "" || restored.ScheduledAtUnixMs != 0 || restored.Body != draft.Body {
		t.Fatalf("取消定时后应恢复为普通草稿: %v", err)
	}

	// 移除拥有草稿的邮箱账户后，不得残留孤儿草稿使统一草稿箱虚标 1
	if err := accounts.Remove(sess.DB, sess.Vault, "acc-a"); err != nil {
		t.Fatalf("accounts.Remove: %v", err)
	}
	assertDraftCountsConsistent(t, mailSvc, "", 0)
	var remainDrafts int
	_ = sess.DB.QueryRow(`SELECT COUNT(1) FROM drafts`).Scan(&remainDrafts)
	if remainDrafts != 0 {
		t.Fatalf("移除账户后 drafts 表仍残留 %d 条记录", remainDrafts)
	}
}
