package syncer

import (
	"context"
	"testing"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/storage"
)

func TestFullSyncJobLifecycleAndFolderPriority(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	_, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc-1','Work','工作','me@studio.example','imap','IMAP','imap','imap.example',993,'SSL/TLS','smtp.example',465,'SSL/TLS',1)`)
	if err != nil {
		t.Fatal(err)
	}

	mailboxes := []struct {
		id        string
		folder    string
		oldestUID int
		exhausted int
		total     int
	}{
		{"acc-1:Drafts", "drafts", 10, 0, 20},
		{"acc-1:Sent", "sent", 50, 0, 120},
		{"acc-1:INBOX", "inbox", 101, 0, 300},
		{"acc-1:Spam", "spam", 25, 0, 40},
	}
	for _, mb := range mailboxes {
		_, err := db.Exec(`INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,last_uid,oldest_uid,history_exhausted,total_count,updated_at)
			VALUES (?,?,?,?,1,300,?,?,?,1)`,
			mb.id, "acc-1", mb.id, mb.folder, mb.oldestUID, mb.exhausted, mb.total)
		if err != nil {
			t.Fatal(err)
		}
	}

	// 默认不包含垃圾箱/废纸篓：应仅计入 inbox/sent/drafts 共 3 个未耗尽邮箱，且优先挑选 inbox
	initSt := loadAccountFullSyncState(db, "acc-1")
	if initSt.State != FullSyncIdle || initSt.RemainingMailboxes != 3 || initSt.RemoteTotal != 440 {
		t.Fatalf("默认全量状态统计异常: %+v", initSt)
	}
	nextMB, ok, err := pickNextFullSyncMailbox(context.Background(), db, "acc-1", false)
	if err != nil || !ok || nextMB.LocalFolder != "inbox" {
		t.Fatalf("期望优先选中 inbox，实际 ok=%v folder=%s err=%v", ok, nextMB.LocalFolder, err)
	}

	// 保存带敏感口令的错误状态，校验脱敏与 includeJunk 持久化
	if err := saveFullSyncJob(db, FullSyncStateDTO{
		AccountID:     "acc-1",
		State:         FullSyncPaused,
		IncludeJunk:   true,
		CurrentFolder: "inbox",
		FetchedCount:  80,
		LastError:     "LOGIN me@studio.example password=super-secret-pass failed",
		StartedAt:     1000,
	}); err != nil {
		t.Fatal(err)
	}
	pausedSt := loadAccountFullSyncState(db, "acc-1")
	if pausedSt.State != FullSyncPaused || !pausedSt.IncludeJunk || pausedSt.RemainingMailboxes != 4 || pausedSt.RemoteTotal != 480 {
		t.Fatalf("开启 IncludeJunk 后状态异常: %+v", pausedSt)
	}
	if pausedSt.LastError == "" || pausedSt.LastError == "LOGIN me@studio.example password=super-secret-pass failed" {
		t.Fatalf("LastError 未脱敏: %q", pausedSt.LastError)
	}

	// 将核心文件夹全部标记耗尽且状态重置为 idle → 自动识别为 completed
	_, _ = db.Exec(`DELETE FROM full_sync_jobs WHERE account_id='acc-1'`)
	_, _ = db.Exec(`UPDATE remote_mailboxes SET history_exhausted=1, oldest_uid=1 WHERE local_folder IN ('inbox','sent','drafts')`)
	doneSt := loadAccountFullSyncState(db, "acc-1")
	if doneSt.State != FullSyncCompleted || doneSt.RemainingMailboxes != 0 {
		t.Fatalf("所有常规文件夹耗尽后应自动识别为 completed: %+v", doneSt)
	}
}

func TestContactBackfillHelpers(t *testing.T) {
	emails := normalizeContactBackfillEmails([]string{
		"  Alice@Example.com ",
		"alice@example.com",
		"invalid-no-at",
		"has space@example.com",
		"bob@acme.io",
	})
	if len(emails) != 2 || emails[0] != "alice@example.com" || emails[1] != "bob@acme.io" {
		t.Fatalf("联系人邮箱归一化异常: %+v", emails)
	}

	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	_, _ = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc-1','Work','工作','me@example.com','imap','IMAP','imap','imap.example',993,'SSL/TLS','smtp.example',465,'SSL/TLS',1)`)
	_, _ = db.Exec(`INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,last_uid,oldest_uid,history_exhausted,total_count,updated_at) VALUES
		('acc-1:Sent','acc-1','Sent','sent',1,100,20,0,100,1),
		('acc-1:INBOX','acc-1','INBOX','inbox',1,200,50,0,200,1),
		('acc-1:Spam','acc-1','Spam','spam',1,30,5,0,30,1)`)
	_, _ = db.Exec(`INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('t1','acc-1','Hi',1)`)
	_, _ = db.Exec(`INSERT INTO messages(id,account_id,thread_id,remote_mailbox_id,remote_uid,folder,sender_email,subject,sent_at,received_at)
		VALUES ('m1','acc-1','t1','acc-1:INBOX',90,'inbox','alice@example.com','Hi',1,1)`)

	mbs, err := listContactBackfillMailboxes(db, []string{"acc-1"})
	if err != nil || len(mbs) != 2 || mbs[0].LocalFolder != "inbox" || mbs[1].LocalFolder != "sent" {
		t.Fatalf("联系人回溯候选邮箱列表异常: err=%v mbs=%+v", err, mbs)
	}

	missing := filterMissingLocalUIDs(db, "acc-1:INBOX", []imap.UID{95, 90, 80, 70}, 2)
	if len(missing) != 2 || missing[0] != 95 || missing[1] != 80 {
		t.Fatalf("缺失 UID 过滤异常，期望跳过已存在的 90 并截断 2 条: %+v", missing)
	}
}
