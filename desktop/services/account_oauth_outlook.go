package services

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/outbox"
	"omnimail/internal/security"
)

func (s *AccountService) resolveOutlookSendMode(smtpDisabled bool, tok *oauth.StoredToken) accounts.SendMode {
	return s.resolveOutlookSendModeForContext(context.Background(), smtpDisabled, tok)
}

func (s *AccountService) resolveOutlookSendModeForContext(parent context.Context, smtpDisabled bool, tok *oauth.StoredToken) accounts.SendMode {
	if !smtpDisabled {
		return accounts.SendSMTP
	}
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	if err := s.tokenMgr.PrepareOutlookGraph(ctx, tok); err != nil {
		return accounts.SendReceiveOnly
	}
	return accounts.SendGraph
}

func tryAlternateOutlookSMTP(ctx context.Context, cfg mailproto.EndpointConfig) error {
	cli, err := mailproto.ConnectSMTP(ctx, cfg)
	if err != nil {
		return err
	}
	_ = cli.Noop()
	_ = cli.Quit()
	return nil
}

func resolveOAuthInitialSMTPHost(provider, email string, isConsumerMSA bool, defaultHost string) string {
	if provider != "outlook" {
		return defaultHost
	}
	if isConsumerMSA || mailproto.IsOutlookConsumerEmail(email) {
		return "smtp-mail.outlook.com"
	}
	return "smtp.office365.com"
}

func classifyOAuthProbeAction(
	done oauth.CompletedOAuth,
	email string,
	probe mailproto.ConnectionTestReport,
) string {
	if !probe.OK && probe.ErrorCode == apperr.CodeProxyUnreachable {
		return "configure_proxy"
	}
	if done.Provider == "outlook" {
		if len(probe.Steps) >= 4 && probe.Steps[2].OK && !probe.Steps[3].OK &&
			done.IsMicrosoftConsumer() && !mailproto.IsOutlookConsumerEmail(email) {
			return "outlook_manage_alias"
		}
		if len(probe.Steps) >= 3 && !probe.Steps[2].OK && probe.ErrorCode != apperr.CodeConnFailed {
			if probe.Steps[2].Stage == "imap" && mailproto.IsOutlookMailboxSessionError(probe.Steps[2].Detail) {
				return "outlook_confirm_mailbox"
			}
			return "outlook_enable_imap"
		}
	}
	if done.Provider == "gmail" && len(probe.Steps) >= 3 && !probe.Steps[2].OK && probe.ErrorCode != apperr.CodeConnFailed {
		return "gmail_enable_imap"
	}
	if !probe.OK && probe.ErrorCode == apperr.CodeConnFailed {
		return "configure_proxy"
	}
	return ""
}

func probeOAuthMailConnection(
	ctx context.Context,
	done oauth.CompletedOAuth,
	email string,
	preset mailproto.ProviderPreset,
) (mailproto.ConnectionTestReport, string, bool) {
	smtpHost := resolveOAuthInitialSMTPHost(done.Provider, email, done.IsMicrosoftConsumer(), preset.DefaultSmtpHost)
	baseCfg := mailproto.EndpointConfig{
		Provider: done.Provider, Email: email, AuthMode: "oauth", Secret: done.Token.AccessToken,
		ImapHost: preset.DefaultImapHost, ImapPort: preset.DefaultImapPort, ImapSecurity: preset.DefaultImapSecurity,
		SmtpHost: smtpHost, SmtpPort: preset.DefaultSmtpPort, SmtpSecurity: preset.DefaultSmtpSecurity,
	}

	probeCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	probe := mailproto.TestConnection(probeCtx, baseCfg)
	cancel()
	if done.Provider == "gmail" {
		return resolveGmailOAuthProbe(ctx, probe, done.Token.AccessToken, outbox.ProbeGmailAPI), smtpHost, false
	}
	return resolveOutlookOAuthProbeWithContext(ctx, done, baseCfg, probe, tryAlternateOutlookSMTP)
}

func resolveOutlookOAuthProbe(
	done oauth.CompletedOAuth, baseCfg mailproto.EndpointConfig, probe mailproto.ConnectionTestReport,
	tryAlternate func(context.Context, mailproto.EndpointConfig) error,
) (mailproto.ConnectionTestReport, string, bool) {
	return resolveOutlookOAuthProbeWithContext(context.Background(), done, baseCfg, probe, tryAlternate)
}

func resolveOutlookOAuthProbeWithContext(
	ctx context.Context, done oauth.CompletedOAuth, baseCfg mailproto.EndpointConfig, probe mailproto.ConnectionTestReport,
	tryAlternate func(context.Context, mailproto.EndpointConfig) error,
) (mailproto.ConnectionTestReport, string, bool) {
	smtpHost := baseCfg.SmtpHost
	if probe.OK {
		return probe, smtpHost, false
	}

	// 若 Outlook 收件 IMAP 已握手成功而首选 SMTP 失败，自动回退尝试另一组微软官方 SMTP 节点（严格复用同一代理上下文）。
	if done.Provider == "outlook" && len(probe.Steps) >= 4 && probe.Steps[2].OK && !probe.Steps[3].OK {
		altHost := mailproto.AlternateOutlookSMTPHost(smtpHost)
		altCfg := baseCfg
		altCfg.SmtpHost = altHost
		altCtx, altCancel := context.WithTimeout(ctx, 18*time.Second)
		altErr := tryAlternate(altCtx, altCfg)
		altCancel()
		if altErr == nil {
			probe.OK = true
			probe.ErrorCode = ""
			probe.Summary = "收发件连接探测全部通过"
			probe.Steps[3].OK = true
			probe.Steps[3].Suggestion = ""
			probe.Steps[3].Detail = "SMTP 发件验证通过（" + altHost + "）"
			return probe, altHost, false
		}
		if probe.ErrorCode == apperr.CodeSMTPAuthDisabled || mailproto.IsOutlookSMTPAuthDisabled(altErr) {
			return probe, smtpHost, true
		}
	}

	if done.Provider == "outlook" {
		probe.Summary = formatOutlookOAuthProbeFailure(done, baseCfg.Email, probe)
	}
	return probe, smtpHost, false
}

func formatOutlookOAuthProbeFailure(
	done oauth.CompletedOAuth,
	email string,
	probe mailproto.ConnectionTestReport,
) string {
	if len(probe.Steps) >= 4 && probe.Steps[2].OK && !probe.Steps[3].OK {
		detail := strings.TrimSpace(security.RedactSensitive(probe.Steps[3].Detail))
		if done.IsMicrosoftConsumer() && !mailproto.IsOutlookConsumerEmail(email) {
			suffix := ""
			if detail != "" {
				suffix = "（服务器返回：" + detail + "）"
			}
			return "该微软个人账号的主要别名是第三方邮箱（" + email + "），微软允许读取收件箱，但不支持使用非微软域名进行 SMTP 发信验证。请前往 account.live.com/names/manage 添加 @outlook.com 别名并设为主要别名，然后重新授权" + suffix + "。"
		}
	}
	summary := probe.Summary
	if len(probe.Steps) >= 3 && !probe.Steps[2].OK {
		if detail := strings.TrimSpace(security.RedactSensitive(probe.Steps[2].Detail)); detail != "" && !strings.Contains(summary, detail) {
			summary += "（服务器返回：" + detail + "）"
		}
	}
	if email != "" && !strings.Contains(summary, email) {
		return "账户 " + email + "：" + summary
	}
	return summary
}
