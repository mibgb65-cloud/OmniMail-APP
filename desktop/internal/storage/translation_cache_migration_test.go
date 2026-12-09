package storage

import (
	"database/sql"
	"testing"
)

func TestRunMigrations_CreatesMailTranslationsTable(t *testing.T) {
	for _, legacyRepair := range []bool{false, true} {
		testTranslationUpgrade(t, legacyRepair)
	}
}

func testTranslationUpgrade(t *testing.T, legacyRepair bool) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA foreign_keys=ON;
	CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY,applied_at INTEGER NOT NULL);
	INSERT INTO schema_migrations VALUES(1,0),(2,0),(3,0),(4,0);
	CREATE TABLE accounts(` + accountsColumns + `);
	CREATE TABLE messages(id TEXT PRIMARY KEY,is_unread INTEGER,folder TEXT,account_id TEXT,remote_mailbox_id TEXT,remote_uid INTEGER,
		sent_at INTEGER,received_at INTEGER,snooze_until INTEGER,is_starred INTEGER,has_attachments INTEGER,thread_id TEXT,
		sender_email TEXT,sender_name TEXT,to_json TEXT,cc_json TEXT,
		body_text TEXT,body_html_sanitized TEXT,raw_headers TEXT,snippet TEXT);
	CREATE TABLE imap_op_queue(account_id TEXT,message_id TEXT,op_type TEXT);
	CREATE TABLE attachments(id TEXT PRIMARY KEY);
	CREATE TABLE remote_mailboxes(id TEXT PRIMARY KEY);
	` + labelsTableDDL + messageLabelsTableDDL + `
	INSERT INTO messages(id) VALUES('sample');`)
	if err != nil {
		t.Fatal(err)
	}
	if legacyRepair {
		if _, err := db.Exec(`INSERT INTO schema_migrations VALUES(5,42)`); err != nil {
			t.Fatal(err)
		}
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	if !hasMigrationVersion(db, 5) {
		t.Fatal("缺少 v5 迁移记录")
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	var repaired bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM mail_repair_history WHERE version=5 AND applied_at=42)`).Scan(&repaired); err != nil || repaired != legacyRepair {
		t.Fatal("旧版修复记录应独立且保留", err)
	}
	if _, err := db.Exec(`INSERT INTO mail_translations(mail_id,target_lang,provider,engine_key,updated_at)
	VALUES('sample','en','ai','test',1); DELETE FROM messages WHERE id='sample'`); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM mail_translations`).Scan(&count); err != nil || count != 0 {
		t.Fatal("缓存未随邮件删除", err)
	}
}
