package storage

import (
	"testing"
)

func TestChatParticipantsMigrationAndTriggers(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer CheckpointAndClose(db)

	if !hasMigrationVersion(db, chatParticipantsMigrationVersion) {
		t.Fatalf("expected migration v%d applied", chatParticipantsMigrationVersion)
	}

	_, err = db.Exec(`
		INSERT INTO accounts(id, name, short_tag, email, provider, provider_label, auth_mode, imap_host, imap_port, imap_security, smtp_host, smtp_port, smtp_security, created_at)
		VALUES ('acc-1', 'Work', 'Work', 'me@company.com', 'gmail', 'Gmail', 'oauth2', 'imap.gmail.com', 993, 'tls', 'smtp.gmail.com', 465, 'tls', 1000)
	`)
	if err != nil {
		t.Fatalf("insert account: %v", err)
	}
	_, err = db.Exec(`INSERT INTO threads(id, account_id, subject, last_msg_at) VALUES ('thr-1', 'acc-1', '合同续约', 2000)`)
	if err != nil {
		t.Fatalf("insert thread: %v", err)
	}
	_, err = db.Exec(`
		INSERT INTO messages(id, account_id, thread_id, folder, sender_name, sender_email, to_json, cc_json, subject, sent_at, received_at)
		VALUES ('msg-1', 'acc-1', 'thr-1', 'inbox', '方明辉', 'Minghui.Fang@StartupXYZ.com',
			'[{"name":"Me","email":"me@company.com"}]',
			'[{"name":"法务李律","email":"legal@startupxyz.com"}]',
			'合同续约', 2000, 2000)
	`)
	if err != nil {
		t.Fatalf("insert message: %v", err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(1) FROM message_participants WHERE message_id='msg-1'`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("expected 3 participants indexed via trigger, got count=%d err=%v", count, err)
	}

	// 验证级联删除
	if _, err := db.Exec(`DELETE FROM messages WHERE id='msg-1'`); err != nil {
		t.Fatalf("delete message: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM message_participants WHERE message_id='msg-1'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("expected cascade cleanup, got count=%d err=%v", count, err)
	}
}
