package storage

import (
	"database/sql"
	"strings"
	"testing"
)

func TestChatPerfMigrationFromV15(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	mustExecChatPerf(t, db, `DROP TRIGGER trg_msg_digest_au; DROP TRIGGER trg_msg_part_au;
		DROP TABLE message_chat_digest;
		DROP INDEX idx_msg_chat_recent; DROP INDEX idx_msg_counts_cover; DROP INDEX idx_msg_mb_recent;
		DELETE FROM schema_migrations WHERE version = 16;`)
	buggy := strings.Replace(chatParticipantsUpdateTriggerDDL, "json_valid(NEW.cc_json) THEN NEW.cc_json", "json_valid(NEW.cc_json) THEN NEW.to_json", 1)
	mustExecChatPerf(t, db, buggy)
	mustExecChatPerf(t, db, `INSERT INTO accounts
		(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc','A','A','a@example.test','imap','IMAP','password','imap.example.test',993,'SSL/TLS','smtp.example.test',465,'SSL/TLS',1);
		INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('thread','acc','测试',1);
		INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at)
			VALUES ('mail','acc','thread','inbox',1,1),('invalid','acc','thread','inbox',1,1);
		UPDATE messages SET to_json='[{"email":"to@example.test"}]',
			cc_json='["旧格式",null,{"email":"before@example.test"}]' WHERE id='mail';
		UPDATE messages SET cc_json='not json' WHERE id='invalid';
		INSERT INTO message_participants(message_id,peer_email,role) VALUES ('mail','stale@example.test','cc');
		UPDATE message_participants SET role='cc' WHERE peer_email='to@example.test';
		INSERT INTO chat_peer_overrides VALUES ('email:to@example.test','automated',42);`)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_participants WHERE role='cc'`, 2)
	for i := 0; i < 2; i++ {
		if err := RunMigrations(db); err != nil {
			t.Fatal(err)
		}
	}
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM schema_migrations WHERE version=16`, 1)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM sqlite_schema WHERE name IN (
		'idx_msg_chat_recent','idx_msg_counts_cover','idx_msg_mb_recent','chat_peer_overrides')`, 4)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_participants WHERE role='cc' AND peer_email='before@example.test'`, 1)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_participants WHERE role='cc' AND peer_email!='before@example.test'`, 0)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_participants WHERE role='to' AND peer_email='to@example.test'`, 1)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM chat_peer_overrides WHERE peer_key='email:to@example.test' AND kind='automated' AND updated_at=42`, 1)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_chat_digest`, 0)
	mustExecChatPerf(t, db, `UPDATE messages SET to_json='[{"email":"to@example.test"}]',
		cc_json='[{"email":"after@example.test"}]' WHERE id='mail';`)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_participants WHERE role='cc' AND peer_email='after@example.test'`, 1)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_participants WHERE role='cc' AND peer_email!='after@example.test'`, 0)

	for _, column := range []string{"body_text", "body_html_sanitized", "raw_headers", "sender_email", "snippet"} {
		mustExecChatPerf(t, db, `INSERT INTO message_chat_digest(message_id) VALUES ('mail');
			UPDATE messages SET is_starred=1 WHERE id='mail';`)
		assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_chat_digest`, 1)
		mustExecChatPerf(t, db, `UPDATE messages SET `+column+`='a@example.test' WHERE id='mail';`)
		assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_chat_digest`, 0)
	}
	mustExecChatPerf(t, db, `INSERT INTO message_chat_digest(message_id) VALUES ('mail');
		DELETE FROM messages WHERE id='mail';`)
	assertChatPerfCount(t, db, `SELECT COUNT(*) FROM message_chat_digest`, 0)
}

func TestChatRecentIndexPreservesCandidateOrderWithoutSort(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	rows, err := db.Query(`EXPLAIN QUERY PLAN SELECT id,account_id,folder,sent_at,received_at,is_unread,is_starred,has_attachments
		FROM messages INDEXED BY idx_msg_chat_recent WHERE folder IN ('inbox','sent','archive') AND snooze_until=0
		ORDER BY received_at DESC,sent_at DESC LIMIT 1500`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(detail + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if details := plan.String(); !strings.Contains(details, "USING COVERING INDEX idx_msg_chat_recent") || strings.Contains(details, "TEMP B-TREE") {
		t.Fatalf("候选选取未使用无排序覆盖扫描：%s", details)
	}
}

func mustExecChatPerf(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatal(err)
	}
}

func assertChatPerfCount(t *testing.T, db *sql.DB, query string, want int) {
	t.Helper()
	var got int
	if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
		t.Fatalf("查询 %s：得到 %d，期望 %d，错误 %v", query, got, want, err)
	}
}
