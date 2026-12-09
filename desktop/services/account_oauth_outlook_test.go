package services

import (
	"errors"
	"strings"
	"testing"

	"omnimail/internal/apperr"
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
		Email:    "1915992742@qq.com",
		TenantID: oauth.MicrosoftConsumerTenantID,
	}
	failedProbe := mailproto.ConnectionTestReport{
		OK:        false,
		ErrorCode: apperr.CodeConnFailed,
		Summary:   "Outlook 收件已通但 SMTP 发件认证被拒绝",
		Steps: []mailproto.ProbeStepResult{
			{Stage: "dns", OK: true},
			{Stage: "tls", OK: true},
			{Stage: "imap", OK: true},
			{Stage: "smtp", OK: false, Detail: "535 5.7.3 Authentication unsuccessful"},
		},
	}
	if action := classifyOAuthProbeAction(msaThirdParty, "1915992742@qq.com", failedProbe); action != "outlook_manage_alias" {
		t.Fatalf("绑定第三方主别名的微软个人号 SMTP 失败应分类为 outlook_manage_alias，实际: %q", action)
	}
	diag := formatOutlookOAuthProbeFailure(msaThirdParty, "1915992742@qq.com", failedProbe)
	if !strings.Contains(diag, "1915992742@qq.com") || !strings.Contains(diag, "account.live.com/names/manage") || !strings.Contains(diag, "535 5.7.3") {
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

func TestOutlookAndGmailOAuthIMAPFailureAndNetworkTimeoutClassification(t *testing.T) {
	rawImapErr := errors.New("imap: NO LOGIN failed (challenge: auth=Bearer secret-oauth-token-12345)")
	code, advice := mailproto.ClassifyIMAPProbeError("outlook", "oauth", rawImapErr)
	if code != apperr.CodeAuthExpired {
		t.Fatalf("Outlook OAuth IMAP NO LOGIN failed 应返回 CodeAuthExpired，实际: %q", code)
	}
	if strings.Contains(advice, "请使用浏览器 OAuth 2.0 授权") {
		t.Fatalf("Outlook OAuth 模式下严禁提示使用浏览器 OAuth 2.0 授权: %q", advice)
	}
	if !strings.Contains(advice, "outlook.live.com") || !strings.Contains(advice, "允许设备和应用使用 IMAP") {
		t.Fatalf("Outlook OAuth IMAP 被拒应给出网页端开启 IMAP 指引: %q", advice)
	}

	outlookDone := oauth.CompletedOAuth{
		Provider: "outlook",
		Email:    "baileemarcantonio00@outlook.com",
		TenantID: oauth.MicrosoftConsumerTenantID,
	}
	imapFailedProbe := mailproto.ConnectionTestReport{
		OK:        false,
		ErrorCode: code,
		Summary:   advice,
		Steps: []mailproto.ProbeStepResult{
			{Stage: "dns", OK: true},
			{Stage: "tls", OK: true},
			{Stage: "imap", OK: false, Detail: rawImapErr.Error(), Suggestion: advice},
			{Stage: "smtp", OK: false},
		},
	}
	if gotAction := classifyOAuthProbeAction(outlookDone, outlookDone.Email, imapFailedProbe); gotAction != "outlook_enable_imap" {
		t.Fatalf("Outlook OAuth IMAP 认证被拒应分类为 outlook_enable_imap，实际: %q", gotAction)
	}
	formatted := formatOutlookOAuthProbeFailure(outlookDone, outlookDone.Email, imapFailedProbe)
	if !strings.Contains(formatted, "baileemarcantonio00@outlook.com") ||
		!strings.Contains(formatted, "outlook.live.com") ||
		!strings.Contains(formatted, "NO LOGIN failed") {
		t.Fatalf("formatOutlookOAuthProbeFailure 缺少账号地址、开启指引或服务端响应详情: %q", formatted)
	}
	if strings.Contains(formatted, "secret-oauth-token-12345") || strings.Contains(formatted, "请使用浏览器 OAuth 2.0 授权") {
		t.Fatalf("formatOutlookOAuthProbeFailure 泄漏敏感令牌或包含自相矛盾提示: %q", formatted)
	}

	// Gmail OAuth IMAP 被拒分类校验
	gCode, gAdvice := mailproto.ClassifyIMAPProbeError("gmail", "oauth", errors.New("NO [ALERT] Application-specific password required"))
	gmailProbe := mailproto.ConnectionTestReport{
		OK: false, ErrorCode: gCode, Summary: gAdvice,
		Steps: []mailproto.ProbeStepResult{{Stage: "dns", OK: true}, {Stage: "tls", OK: true}, {Stage: "imap", OK: false}},
	}
	if act := classifyOAuthProbeAction(oauth.CompletedOAuth{Provider: "gmail"}, "u@gmail.com", gmailProbe); act != "gmail_enable_imap" {
		t.Fatalf("Gmail OAuth IMAP 被拒应返回 gmail_enable_imap，实际: %q", act)
	}

	// 网络超时与 EOF 必须返回 CodeConnFailed 而非认证被拒，且不误导开启 IMAP
	for _, netErr := range []error{errors.New("read tcp 10.0.0.2:51234->52.96.0.1:993: i/o timeout"), errors.New("unexpected EOF")} {
		nCode, nAdvice := mailproto.ClassifyIMAPProbeError("outlook", "oauth", netErr)
		if nCode != apperr.CodeConnFailed {
			t.Fatalf("网络错误 %v 应返回 CodeConnFailed，实际: %q (%s)", netErr, nCode, nAdvice)
		}
		netProbe := imapFailedProbe
		netProbe.ErrorCode = nCode
		if act := classifyOAuthProbeAction(outlookDone, outlookDone.Email, netProbe); act != "configure_proxy" {
			t.Fatalf("网络超时不应误分类为开启 IMAP 动作，实际: %q", act)
		}
	}
}

func TestOutlookMailboxSessionFailureOffersMailboxConfirmation(t *testing.T) {
	detail := "imap: NO User is authenticated but not connected."
	code, advice := mailproto.ClassifyIMAPProbeError("outlook", "oauth", errors.New(detail))
	if !strings.Contains(advice, "确认主邮箱地址") || strings.Contains(advice, "outlook.live.com") {
		t.Fatal("邮箱会话异常不应再引导用户切换 IMAP 开关")
	}
	report := mailproto.ConnectionTestReport{
		ErrorCode: code,
		Steps: []mailproto.ProbeStepResult{
			{Stage: "dns", OK: true}, {Stage: "tls", OK: true}, {Stage: "imap", Detail: detail},
		},
	}
	done := oauth.CompletedOAuth{Provider: "outlook"}
	if got := classifyOAuthProbeAction(done, "test@outlook.example", report); got != "outlook_confirm_mailbox" {
		t.Fatalf("邮箱会话异常应提供显式邮箱重试，实际：%q", got)
	}
}
