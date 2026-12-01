package storage

import (
	"strings"
	"testing"
)

func TestJMAPMigrationV7PreservesAccountAndForeignKeys(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	// 在写入夹具之前重建真正的 v7 表，确保测试命中已有约束而非新库直建流程。
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA foreign_keys=OFF;
		CREATE TABLE accounts_v7 (` + accountsColumns + `,
			send_mode TEXT NOT NULL DEFAULT 'smtp' CHECK(send_mode IN ('smtp','graph','receive-only')));
		DROP TABLE accounts;
		ALTER TABLE accounts_v7 RENAME TO accounts;
		PRAGMA foreign_keys=ON;
		DELETE FROM schema_migrations WHERE version>=10;
		INSERT INTO mcp_clients(id,name,token_prefix,token_hash,scopes_json,created_at,updated_at,detected_client)
			VALUES('client','MCP','fixture','hash-fixture','[]',1,1,'test-peer');
		DROP INDEX idx_msg_acc_remote_id;
		ALTER TABLE messages DROP COLUMN remote_msg_id;
		ALTER TABLE messages DROP COLUMN remote_thread_id;
		ALTER TABLE messages DROP COLUMN remote_blob_id;
		ALTER TABLE remote_mailboxes DROP COLUMN remote_role;
		ALTER TABLE remote_mailboxes DROP COLUMN remote_id;
		ALTER TABLE attachments DROP COLUMN remote_blob_id;
		ALTER TABLE imap_op_queue DROP COLUMN remote_msg_id;
		INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,
			smtp_host,smtp_port,smtp_security,created_at,send_mode)
		VALUES('a','原邮箱','邮箱','a@example.test','outlook','Outlook','oauth','imap.example.test',993,'SSL/TLS',
			'smtp.example.test',587,'STARTTLS',1,'graph');
		INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('t','a','测试',1);
		INSERT INTO messages(id,account_id,thread_id,folder,subject,sent_at,received_at) VALUES('m','a','t','inbox','测试',1,1);
		INSERT INTO attachments(id,message_id,filename) VALUES('attachment','m','file.txt');`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE accounts SET send_mode='jmap'`); err == nil {
		t.Fatal("v7 不应允许 JMAP 发信")
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	var peer string
	if err := db.QueryRow(`SELECT detected_client FROM mcp_clients WHERE id='client'`).Scan(&peer); err != nil || peer != "test-peer" ||
		!hasMigrationVersion(db, 8) || !hasMigrationVersion(db, 9) || !hasMigrationVersion(db, 10) {
		t.Fatal("JMAP 迁移覆盖了 MCP 数据或版本记录", err)
	}
	var name, protocol, mode, sender string
	if err := db.QueryRow(`SELECT name,protocol,send_mode,smtp_host FROM accounts WHERE id='a'`).Scan(&name, &protocol, &mode, &sender); err != nil ||
		name != "原邮箱" || protocol != "imap" || mode != "graph" || sender != "smtp.example.test" {
		t.Fatal("账户信息未完整保留", err)
	}
	if _, err := db.Exec(`UPDATE accounts SET send_mode='jmap' WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	var linked int
	err = db.QueryRow(`SELECT COUNT(*) FROM attachments a JOIN messages m ON a.message_id=m.id JOIN accounts x ON x.id=m.account_id`).Scan(&linked)
	if err != nil || linked != 1 {
		t.Fatal("原邮件或附件被删除", err)
	}
	err = db.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&linked)
	if err != nil || linked != 0 {
		t.Fatal("外键不完整", err)
	}
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&linked); err != nil || linked != 1 {
		t.Fatal("外键检查未恢复", err)
	}
	if _, err := db.Exec(`UPDATE accounts SET protocol='pop' WHERE id='a'`); err == nil || !strings.Contains(err.Error(), "CHECK") {
		t.Fatal("非法协议未被拒绝", err)
	}
}
