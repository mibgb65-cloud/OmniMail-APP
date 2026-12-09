package accounts

import (
	"testing"

	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func TestCreateJMAPSeparatesCredentialsAndPreservesRemoteIdentity(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	vault, err := security.OpenVault("jmap-test", dir)
	if err != nil {
		t.Fatal(err)
	}
	req := ConnectRequest{
		Email: "tester@example.test", Provider: "jmap", AuthMode: "basic", Username: "mail-user",
		Secret: " pass with spaces ", JmapSessionURL: "https://mail.example.test/jmap",
	}
	report := jmap.ProbeResult{ConnectionTestReport: mailproto.ConnectionTestReport{OK: true}, AccountID: "remote", CanSend: true}
	dto, err := CreateJMAP(db, vault, req, report)
	if err != nil {
		t.Fatal(err)
	}
	if dto.Protocol != "jmap" || dto.SendMode != SendJMAP || !dto.HasCredential || dto.Username != "mail-user" || !dto.IsDefault {
		t.Fatal("JMAP 账户 DTO 错误", dto)
	}
	if got, ok := vault.Get(VaultJMAPKey(dto.ID)); !ok || got != req.Secret {
		t.Fatal("Basic 密码未完整保存在 JMAP 凭据盒")
	}
	if _, ok := vault.Get(VaultImapPassKey(dto.ID)); ok {
		t.Fatal("JMAP 凭据不应写入 IMAP 槽")
	}
	report.AccountID = "another-account"
	if err := SaveJMAPConfig(db, vault, dto.ID, JMAPConfig(req), report); err == nil {
		t.Fatal("现有账户不得静默迁移到另一个远端账户")
	}
}
