package storage_test

import (
	"testing"

	"omnimail/internal/search"
	"omnimail/internal/storage"
)

func TestOtpMigrationFromV11AndSearchDTO(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	_, err = db.Exec(`DELETE FROM schema_migrations WHERE version=12;
		ALTER TABLE messages DROP COLUMN otp_json;
		INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at,send_mode)
		VALUES('otp-account','Test','T','me@example.test','gmail','Gmail','oauth','localhost',143,'none','localhost',25,'none',1,'gmail_api');
		INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('otp-thread','otp-account','测试',1);
		INSERT INTO messages(id,account_id,thread_id,folder,subject,sent_at,received_at)
		VALUES('otp-mail','otp-account','otp-thread','inbox','测试',1,1);`)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := storage.RunMigrations(db); err != nil {
			t.Fatal(err)
		}
	}
	var raw, sendMode string
	var v11, v12 int
	if err := db.QueryRow(`SELECT m.otp_json, a.send_mode,
		(SELECT COUNT(*) FROM schema_migrations WHERE version=11),
		(SELECT COUNT(*) FROM schema_migrations WHERE version=12)
		FROM messages m JOIN accounts a ON a.id=m.account_id WHERE m.id='otp-mail'`).
		Scan(&raw, &sendMode, &v11, &v12); err != nil || raw != "" || sendMode != "gmail_api" || v11 != 1 || v12 != 1 {
		t.Fatal("旧邮件或幂等迁移记录不正确", err)
	}
	_, err = db.Exec(`UPDATE messages SET otp_json=? WHERE id='otp-mail'`,
		`{"code":"482910","issuer":"测试","source":"local","confidence":0.9,"expiresAtUnixMs":600001,"extractedAtMs":1}`)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := search.GetThreadDetail(db, "otp-mail", true)
	if err != nil || detail.Otp == nil || detail.Otp.Source != "local" {
		t.Fatal("详情 DTO 未加载验证码", err)
	}
	list, err := search.ListMessages(db, search.MailSearchQuery{Folder: "inbox"}, true)
	if err != nil || len(list.Items) != 1 || list.Items[0].Otp == nil || list.Items[0].Otp.Code != detail.Otp.Code {
		t.Fatal("列表和详情 DTO 不一致", err)
	}
}
