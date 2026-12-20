package services

import (
	"context"
	"omnimail/internal/storage"
	"testing"
)

func TestCalendarCompletionIsolationAndReopen(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, q := range []string{
		`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,
		smtp_host,smtp_port,smtp_security,created_at) VALUES ('acc','Work','W','org@example.test','imap','IMAP','password',
		'example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`,
		`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,
		smtp_host,smtp_port,smtp_security,created_at) VALUES ('other','Work','W','second@example.test','imap','IMAP','password',
		'example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`,
		`INSERT INTO calendar_events (uid,account_id,title,start_at,end_at,rsvp_status,method) VALUES
 ('shared','acc','A',1000,2000,'pending','REQUEST'),('shared','other','B',1000,2000,'accepted','REQUEST'),('void','acc','C',1000,2000,'accepted','CANCEL')`,
	} {
		if _, err := db.Exec(q); err != nil {
			db.Close()
			t.Fatal(err)
		}
	}
	if err := setCalendarCompleted(ctx, db, "acc", "shared", true); err != nil {
		t.Fatal(err)
	}
	if err := storage.CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	events, err := listCalendarEvents(ctx, db, 500, 2500)
	if err != nil || len(events) != 3 {
		t.Fatalf("read events: %v %d", err, len(events))
	}
	for _, e := range events {
		if e.AccountID == "acc" && e.UID == "shared" {
			if e.CompletedAtMs <= 0 || e.RSVP != "pending" {
				t.Fatal("完成时间或回复状态不正确")
			}
		} else if e.CompletedAtMs != 0 {
			t.Fatal("影响了其他账号或事件")
		}
	}
	if setCalendarCompleted(ctx, db, "acc", "void", true) == nil {
		t.Fatal("已取消的日程不能勾选")
	}
	if err := setCalendarCompleted(ctx, db, "acc", "shared", false); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM calendar_events WHERE completed_at>0").Scan(&n); err != nil || n != 0 {
		t.Fatalf("恢复未完成失败 %v", err)
	}
}
