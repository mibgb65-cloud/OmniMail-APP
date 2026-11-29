package accounts

import (
	"encoding/json"
	"strings"
	"testing"

	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func TestAccountCRUDAndCredentialIsolation(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	vault, err := security.OpenVault("personal", dir)
	if err != nil {
		t.Fatal(err)
	}

	acc1, err := Create(db, vault, ConnectRequest{
		Email:     "dev@gmail.com",
		Provider:  "gmail",
		AuthMode:  "app-password",
		Secret:    "abcd efgh ijkl mnop",
		SkipProbe: true,
	})
	if err != nil {
		t.Fatalf("创建账户失败: %v", err)
	}
	if !acc1.IsDefault || !acc1.HasCredential || acc1.Name != "Gmail" {
		t.Fatalf("首个账户应自动设为默认、已存凭据且使用精简默认名 Gmail: %+v", acc1)
	}

	rawDTO, _ := json.Marshal(acc1)
	if strings.Contains(string(rawDTO), "abcdefghijklmnop") || strings.Contains(string(rawDTO), "abcd efgh") {
		t.Fatal("严重违规：EmailAccountDTO 序列化结果中暴露了明文密码")
	}

	acc2, err := Create(db, vault, ConnectRequest{
		Email:     "ops@naver.com",
		Provider:  "nevermail",
		AuthMode:  "app-password",
		Secret:    "NAVERSECRET99",
		SkipProbe: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if acc2.Name != "Naver" {
		t.Fatalf("Naver 默认简称应为 Naver，实际: %q", acc2.Name)
	}
	if err := SetDefault(db, acc2.ID); err != nil {
		t.Fatalf("SetDefault 失败: %v", err)
	}
	if err := Remove(db, vault, acc1.ID); err != nil {
		t.Fatalf("Remove 失败: %v", err)
	}
	if _, ok := vault.Get(VaultImapPassKey(acc1.ID)); ok {
		t.Fatal("删除账户后凭据盒中不应残留其密码")
	}
}

func TestAccountDefaultConciseNamesAndRenamePersistence(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	vault, err := security.OpenVault("work", dir)
	if err != nil {
		t.Fatal(err)
	}

	imapAcc, err := Create(db, vault, ConnectRequest{
		Email:        "xiarui@ganlion.cc",
		Provider:     "imap",
		AuthMode:     "imap",
		Secret:       "SecretPass123",
		ImapHost:     "imap.exmail.qq.com",
		ImapPort:     993,
		ImapSecurity: "SSL/TLS",
		SmtpHost:     "smtp.exmail.qq.com",
		SmtpPort:     465,
		SmtpSecurity: "SSL/TLS",
		SkipProbe:    true,
	})
	if err != nil {
		t.Fatalf("创建 IMAP 企业账户失败: %v", err)
	}
	if imapAcc.Name != "ganlion.cc" || imapAcc.ShortTag != "ganlion.cc" {
		t.Fatalf("手动 IMAP 未命名时应默认使用邮箱域名 ganlion.cc: got name=%q shortTag=%q", imapAcc.Name, imapAcc.ShortTag)
	}

	newName := "腾讯企业邮"
	renamed, err := Update(db, vault, UpdateRequest{
		ID:   imapAcc.ID,
		Name: &newName,
	})
	if err != nil {
		t.Fatalf("重命名账户失败: %v", err)
	}
	if renamed.Name != "腾讯企业邮" || renamed.ShortTag != "腾讯企业邮" {
		t.Fatalf("Update 仅更新 Name 时应同步刷新 ShortTag: got name=%q shortTag=%q", renamed.Name, renamed.ShortTag)
	}

	reloaded, err := GetByID(db, vault, imapAcc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Name != "腾讯企业邮" || reloaded.ShortTag != "腾讯企业邮" {
		t.Fatalf("重命名未落盘持久化: %+v", reloaded)
	}

	exmailAcc, err := Create(db, vault, ConnectRequest{
		Email:     "ops@ganlion.cc",
		Provider:  "tencent_exmail",
		AuthMode:  "app-password",
		Secret:    "ExmailSecret123",
		SkipProbe: true,
	})
	if err != nil {
		t.Fatalf("创建腾讯企业邮账户失败: %v", err)
	}
	if exmailAcc.Name != "腾讯企业邮" || exmailAcc.ProviderLabel != "腾讯企业邮" {
		t.Fatalf("腾讯企业邮预设默认名称异常: %+v", exmailAcc)
	}
}

func TestUpsertOAuthAccountReauthAndOutlookSmtpDefault(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	vault, err := security.OpenVault("reauth", dir)
	if err != nil {
		t.Fatal(err)
	}

	first, existed, err := UpsertOAuthAccount(db, vault, ConnectRequest{
		Name:      "我的个人 Outlook",
		Email:     "User@Hotmail.com",
		Provider:  "outlook",
		AuthMode:  "oauth",
		SkipProbe: true,
	}, SendReceiveOnly)
	if err != nil || existed {
		t.Fatalf("首次接入 Outlook OAuth 失败: existed=%v err=%v", existed, err)
	}
	if first.Smtp.Host != "smtp-mail.outlook.com" || first.Imap.Host != "outlook.office365.com" {
		t.Fatalf("个人 Hotmail 默认 SMTP 应路由至 smtp-mail.outlook.com: %+v", first)
	}
	if first.SendMode != SendReceiveOnly || first.Status != "connected" || first.IsDefault {
		t.Fatal("仅收件账号应可同步，但不能成为初始默认发件账号")
	}

	// 模拟令牌失效后重新走浏览器 OAuth 授权，必须原地更新账号状态与端点且不抛重复键错误
	UpdateStatus(db, first.ID, "auth-expired", "邮箱授权已失效", 0)
	reauthed, existed2, err := UpsertOAuthAccount(db, vault, ConnectRequest{
		Name:      "新显示名不应覆盖用户自取名",
		Email:     "user@hotmail.com",
		Provider:  "outlook",
		AuthMode:  "oauth",
		SkipProbe: true,
	}, SendGraph)
	if err != nil || !existed2 {
		t.Fatalf("重新授权应命中既有账号更新: existed=%v err=%v", existed2, err)
	}
	if reauthed.ID != first.ID || reauthed.SendMode != SendGraph || reauthed.Status != "connected" || reauthed.LastError != "" || reauthed.Name != "我的个人 Outlook" {
		t.Fatalf("重新授权更新结果不符: %+v", reauthed)
	}

	if _, dupErr := Create(db, vault, ConnectRequest{Email: "USER@hotmail.com", Provider: "outlook", SkipProbe: true}); dupErr == nil {
		t.Fatal("普通 Create 对同邮箱重复添加应拦截报错")
	}

	if _, _, crossErr := UpsertOAuthAccount(db, vault, ConnectRequest{
		Email: "user@hotmail.com", Provider: "gmail", AuthMode: "oauth", SkipProbe: true,
	}, SendSMTP); crossErr == nil {
		t.Fatal("UpsertOAuthAccount 严禁使用不同服务商覆盖已接入的同名邮箱账户")
	}
}
