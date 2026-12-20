package services

import (
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailimport"
)

func TestStartMailImportPstUploadSwitchRequiresImapTarget(t *testing.T) {
	contacts, sess := directoryFixture(t)
	mail := NewMailService(contacts.mgr, nil, nil)
	archive, err := accounts.CreateLocalArchive(sess.DB, sess.Vault, accounts.CreateLocalArchiveRequest{Name: "离线归档"})
	if err != nil {
		t.Fatal(err)
	}
	// 空账户与空路径在启动导入前拒绝。
	if _, err := mail.StartMailImport(mailimport.ImportRequest{Paths: []string{"sample.pst"}}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("空账户未拒绝：%v", err)
	}
	if _, err := mail.StartMailImport(mailimport.ImportRequest{AccountID: "first"}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("空路径未拒绝：%v", err)
	}
	// 本地归档账户不能开启“上传到 IMAP”开关。
	if _, err := mail.StartMailImport(mailimport.ImportRequest{AccountID: archive.ID, Paths: []string{"sample.pst"}, UploadPST: true}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("本地归档允许上传 PST：%v", err)
	}
	// 不存在的账户在启动前拒绝。
	if _, err := mail.StartMailImport(mailimport.ImportRequest{AccountID: "missing", Paths: []string{"sample.pst"}, UploadPST: true}); err == nil {
		t.Fatal("不存在的账户未拒绝")
	}
}
