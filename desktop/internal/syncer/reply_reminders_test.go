package syncer

import (
	"omnimail/internal/followup"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
	"path/filepath"
	"testing"
	"time"
)

func TestReplyReminderLifecycle(t *testing.T) {
	db, ctx := unreadFixture(t, 3), t.Context()
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	set := func(id string, days int) {
		t.Helper()
		if err := followup.Set(ctx, db, "a", id, days, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []int{-1, 366} {
		if err := followup.Set(ctx, db, "a", "1", bad, now); err == nil {
			t.Fatal("非法天数")
		}
	}
	if err := followup.Set(ctx, db, "b", "1", 1, now); err == nil {
		t.Fatal("跨账户")
	}
	set("1", 1)
	set("1", 3)
	set("2", 3)
	set("3", 1)
	set("3", 0)
	items, err := followup.List(ctx, db)
	if err != nil || len(items) != 2 || items[0].DueAt != now.AddDate(0, 0, 3).UnixMilli() {
		t.Fatal(items, err)
	}
	for _, c := range []struct{ days, count int }{{1, 0}, {4, 2}, {5, 0}} {
		due, err := followup.Claim(ctx, db, now.AddDate(0, 0, c.days))
		if err != nil || due.Count != c.count {
			t.Fatal(due, err)
		}
	}
	for _, want := range []int{2, 0} {
		due, err := followup.ClaimInApp(ctx, db, now.AddDate(0, 0, 5))
		if err != nil || due.Count != want {
			t.Fatal("工作台启动领取提醒", due, err)
		}
	}
	set("1", 1)
	if due, err := followup.ClaimInApp(ctx, db, now.AddDate(0, 0, 2)); err != nil || due.Count != 1 {
		t.Fatal("改期后需要重新提醒", due, err)
	}
	mustHistoryExec(t, db, `INSERT INTO drafts(id,account_id,mode,reply_to_mail_id,updated_at) VALUES('d','a','forward','1',0)`)
	mustHistoryExec(t, db, `INSERT INTO outbox_jobs(id,account_id,draft_id,raw_mime_sha256,state,not_before_at,created_at,updated_at) VALUES('j','a','d','raw','queued',0,0,0)`)
	mustHistoryExec(t, db, `UPDATE outbox_jobs SET state='sent'`)
	checkCount(t, db, "SELECT count(*) FROM reply_reminders", 2)
	set("1", 2)
	mustHistoryExec(t, db, `UPDATE drafts SET mode='reply-all'`)
	mustHistoryExec(t, db, `UPDATE outbox_jobs SET state='failed'`)
	checkCount(t, db, "SELECT count(*) FROM reply_reminders", 2)
	mustHistoryExec(t, db, `UPDATE outbox_jobs SET state='sent'`)
	checkCount(t, db, "SELECT count(*) FROM reply_reminders WHERE message_id='1'", 0)
	if err := followup.Set(ctx, db, "a", "1", 1, now); err == nil {
		t.Fatal("本机已回复的原信仍可重新添加提醒")
	}
	mustHistoryExec(t, db, `UPDATE messages SET folder='trash' WHERE id='2'`)
	checkCount(t, db, "SELECT count(*) FROM reply_reminders", 0)
}

func TestReplyReminderPersistsAcrossReopen(t *testing.T) {
	db := unreadFixture(t, 1)
	var path string
	if err := db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	ctx, now := t.Context(), time.Now()
	if err := followup.Set(ctx, db, "a", "1", 1, now.AddDate(0, 0, -2)); err != nil {
		t.Fatal(err)
	}
	if due, err := followup.Claim(ctx, db, now); err != nil || due.Count != 1 {
		t.Fatal("后台未领取到期通知", due, err)
	}
	for _, want := range []int{1, 0} {
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		reopened, err := storage.OpenProfileDB(filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		db = reopened
		t.Cleanup(func() { reopened.Close() })
		if due, err := followup.ClaimInApp(ctx, db, now); err != nil || due.Count != want {
			t.Fatal("重启后应用内提醒数量不符", due, err)
		}
		if due, err := followup.Claim(ctx, db, now); err != nil || due.Count != 0 {
			t.Fatal("系统通知重复", due, err)
		}
	}
}

func TestSyncedReplyDismissesExactReminder(t *testing.T) {
	db := unreadFixture(t, 2)
	mustHistoryExec(t, db, `UPDATE messages SET rfc_message_id=id||'@test'`)
	for _, id := range []string{"1", "2"} {
		if err := followup.Set(t.Context(), db, "a", id, 2, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	for i, c := range []struct {
		account, folder, subject string
		count                    int
	}{
		{"a", "drafts", "Re: letter", 2}, {"a", "sent", "Fwd: letter", 2}, {"b", "sent", "Re: letter", 2}, {"a", "sent", "Re: letter", 1},
	} {
		_, _, err := IngestMessage(db, nil, nil, IngestInput{Folder: c.folder, AccountID: c.account, RemoteUID: uint32(i + 10), RemoteMailboxID: c.account + ":" + c.folder, Parsed: &mailproto.ParsedEmail{InReplyTo: "<1@test>", Subject: c.subject}})
		if err != nil {
			t.Fatal(err)
		}
		checkCount(t, db, "SELECT count(*) FROM reply_reminders", c.count)
	}
	mustHistoryExec(t, db, `UPDATE messages SET folder='imap:project' WHERE folder='sent'`)
	if err := followup.Set(t.Context(), db, "a", "1", 3, time.Now()); err == nil {
		t.Fatal("已发副本归类后丢失回复状态")
	}
	if err := followup.Set(t.Context(), db, "a", "2", 3, time.Now()); err != nil {
		t.Fatal("同会话的其他邮件仍应可设置提醒", err)
	}
}
