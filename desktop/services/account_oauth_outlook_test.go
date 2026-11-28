package services

import (
	"strings"
	"testing"

	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
)

func TestResolveInitialSMTPHostAndThirdPartyAliasDiagnostic(t *testing.T) {
	if got := resolveOAuthInitialSMTPHost("outlook", "1915992742@qq.com", true, "smtp.office365.com"); got != "smtp-mail.outlook.com" {
		t.Fatalf("MSA 租户（含绑定第三方邮箱）首选 SMTP 应为 smtp-mail.outlook.com，实际: %q", got)
	}
	if got := resolveOAuthInitialSMTPHost("outlook", "staff@contoso.com", false, "smtp.office365.com"); got != "smtp.office365.com" {
		t.Fatalf("组织租户首选 SMTP 应为 smtp.office365.com，实际: %q", got)
	}
	if mailproto.AlternateOutlookSMTPHost("smtp-mail.outlook.com") != "smtp.office365.com" ||
		mailproto.AlternateOutlookSMTPHost("smtp.office365.com") != "smtp-mail.outlook.com" {
		t.Fatal("AlternateOutlookSMTPHost 双向互换异常")
	}

	msaThirdParty := oauth.CompletedOAuth{
		Provider: "outlook",
		Email:    "user@qq.com",
		TenantID: oauth.MicrosoftConsumerTenantID,
	}
	failedProbe := mailproto.ConnectionTestReport{
		OK:      false,
		Summary: "Outlook 收件已通但 SMTP 发件认证被拒绝",
		Steps: []mailproto.ProbeStepResult{
			{Stage: "dns", OK: true},
			{Stage: "tls", OK: true},
			{Stage: "imap", OK: true},
			{Stage: "smtp", OK: false, Detail: "535 5.7.3 Authentication unsuccessful"},
		},
	}
	diag := formatOutlookOAuthProbeFailure(msaThirdParty, "user@qq.com", failedProbe)
	if !strings.Contains(diag, "user@qq.com") || !strings.Contains(diag, "account.live.com/names/manage") || !strings.Contains(diag, "535 5.7.3") {
		t.Fatalf("绑定第三方主别名的微软个人账户应给出添加 @outlook.com 别名的明确指引与响应码: %q", diag)
	}

	normalOutlook := oauth.CompletedOAuth{
		Provider: "outlook",
		Email:    "alice@outlook.com",
		TenantID: oauth.MicrosoftConsumerTenantID,
	}
	diagNormal := formatOutlookOAuthProbeFailure(normalOutlook, "alice@outlook.com", failedProbe)
	if !strings.Contains(diagNormal, "alice@outlook.com") {
		t.Fatalf("常规 Outlook 失败提示应明确展示识别到的账号地址: %q", diagNormal)
	}
}
