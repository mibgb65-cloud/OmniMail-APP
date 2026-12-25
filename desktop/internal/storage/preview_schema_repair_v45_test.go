package storage

import (
	"omnimail/internal/followup"
	"strings"
	"testing"
)

func TestPreviewSchemaRepairRestoresMailIngest(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`DROP TRIGGER IF EXISTS automation_answer_change`,
		`DROP TRIGGER IF EXISTS automation_threshold_answered_messages_insert`,
		`DROP TRIGGER IF EXISTS automation_threshold_answered_messages_update`,
		`DROP TRIGGER IF EXISTS automation_threshold_answered_messages_delete`,
		`DROP TRIGGER IF EXISTS resolve_reply_reminder`,
		`DROP TRIGGER IF EXISTS clear_sent_reminder`,
		`DROP TRIGGER IF EXISTS omni_approval_invalidate`,
		`DROP TABLE answered_messages`,
		`DROP TABLE pending_html_repairs`,
		`DROP INDEX IF EXISTS idx_msg_folder_cursor`,
		`DROP INDEX IF EXISTS idx_msg_account_cursor`,
		`DROP INDEX IF EXISTS idx_outbox_message`,
		`DROP INDEX IF EXISTS idx_att_cache_hash`,
		`DROP INDEX IF EXISTS omni_draft`,
		`ALTER TABLE reply_reminders DROP COLUMN shown_at`,
		`DELETE FROM schema_migrations WHERE version=?`,
		`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
		 imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
		 'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`,
		`INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('t','a','同步测试',1)`,
		`INSERT INTO messages(id,account_id,thread_id,folder,received_at,sent_at,rfc_message_id)
		 VALUES('m1','a','t','inbox',1,1,'reply@example.test')`,
		`INSERT INTO reply_reminders(message_id,due_at,days) VALUES('m1',2,1)`,
	} {
		if stmt == `DELETE FROM schema_migrations WHERE version=?` {
			if _, err := db.Exec(stmt, previewSchemaRepairVersion); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO answered_messages(message_id) VALUES('m1')`); err == nil || !strings.Contains(err.Error(), "no such table: answered_messages") {
		t.Fatalf("预期复现缺表错误，实际: %v", err)
	}
	if err := CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	if !hasMigrationVersion(db, previewSchemaRepairVersion) {
		t.Fatal("缺少 v45 迁移记录")
	}
	for _, table := range []string{"answered_messages", "pending_html_repairs"} {
		if !legacyTableExists(t, db, table) {
			t.Fatalf("缺少表 %s", table)
		}
	}
	if !legacyHasColumn(t, db, "reply_reminders", "shown_at") {
		t.Fatal("reply_reminders 缺少 shown_at 列")
	}
	for _, index := range []string{"idx_msg_folder_cursor", "idx_msg_account_cursor", "idx_outbox_message", "idx_att_cache_hash", "omni_draft"} {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='index' AND name=?`, index).Scan(&n); err != nil || n != 1 {
			t.Fatalf("缺少索引 %s: %d %v", index, n, err)
		}
	}
	for _, trigger := range []string{"resolve_reply_reminder", "omni_approval_invalidate", "automation_answer_change"} {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND name=?`, trigger).Scan(&n); err != nil || n != 1 {
			t.Fatalf("缺少触发器 %s: %d %v", trigger, n, err)
		}
	}
	var shownAt int64
	if err := db.QueryRow(`SELECT shown_at FROM reply_reminders WHERE message_id='m1'`).Scan(&shownAt); err != nil || shownAt != 0 {
		t.Fatalf("原有提醒未保留或显示时间错误：%d %v", shownAt, err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,received_at,sent_at) VALUES('m2','a','t','sent',2,2);
		INSERT INTO pending_html_repairs(message_id) VALUES('m2')`); err != nil {
		t.Fatalf("修复后邮件或 HTML 修复队列写入失败：%v", err)
	}
	if err := followup.ClearSyncedReply(tx, "a", "<reply@example.test>", "Re: 同步测试"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var answered, reminders, total int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM answered_messages WHERE message_id='m1'),
		(SELECT count(*) FROM reply_reminders WHERE message_id='m1'),
		(SELECT sum(total) FROM mail_folder_counts WHERE account_id='a')`).Scan(&answered, &reminders, &total); err != nil {
		t.Fatal(err)
	}
	if answered != 1 || reminders != 0 || total != 2 {
		t.Fatalf("已回复记录、待回复提醒或邮件计数错误：%d %d %d", answered, reminders, total)
	}
	assertIntegrity(t, db)
}
