package storage

import "testing"

func TestMigrationV11PreservesJMAPAccountAndDependentRows(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA foreign_keys=OFF;
		DROP TABLE accounts;
		CREATE TABLE accounts (` + accountsColumns + `,` + accountSendModeJMAP + `,` + jmapAccountColumns + `);
		PRAGMA foreign_keys=ON;
		DELETE FROM schema_migrations WHERE version=11;
		INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,
			smtp_host,smtp_port,smtp_security,created_at,send_mode,protocol,jmap_session_url,jmap_account_id,jmap_push_state)
		VALUES ('j','JMAP','J','j@example.test','fastmail','Fastmail','app-password','',0,'','',0,'',1,'jmap','jmap','https://example.test/jmap','remote','polling_fallback'),
			('g','Gmail','G','g@example.test','gmail','Gmail','oauth','imap.gmail.com',993,'SSL/TLS','smtp.gmail.com',465,'SSL/TLS',1,'smtp','imap','','','idle');
		INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('t','j','邮件',1);
		INSERT INTO messages(id,account_id,thread_id,folder,subject,sent_at,received_at) VALUES('m','j','t','inbox','邮件',1,1);`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE accounts SET send_mode='gmail_api' WHERE id='g'`); err == nil {
		t.Fatal("v10 不应接受 gmail_api")
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE accounts SET send_mode='gmail_api' WHERE id='g'`); err != nil {
		t.Fatal(err)
	}
	var rows, bad, enabled int
	if err := db.QueryRow(`SELECT count(*) FROM messages m JOIN accounts a ON a.id=m.account_id
		WHERE m.id='m' AND a.send_mode='jmap' AND a.jmap_session_url='https://example.test/jmap' AND a.jmap_account_id='remote' AND a.jmap_push_state='polling_fallback'`).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("未保留 JMAP 与关联邮件 %d: %v", rows, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&bad); err != nil || bad != 0 {
		t.Fatalf("迁移后外键异常 %d: %v", bad, err)
	}
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&enabled); err != nil || enabled != 1 || !hasMigrationVersion(db, 11) {
		t.Fatal("迁移记录或外键状态异常", err)
	}
}
