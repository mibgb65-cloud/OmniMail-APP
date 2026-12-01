package services

import (
	"context"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

func resolveGmailOAuthProbe(ctx context.Context, report mailproto.ConnectionTestReport, token string,
	probeAPI func(context.Context, string) error,
) mailproto.ConnectionTestReport {
	if report.OK || !report.SMTPNetworkBlocked || len(report.Steps) < 4 ||
		!report.Steps[2].OK || report.Steps[3].OK || ctx.Err() != nil {
		return report
	}
	probeCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if err := probeAPI(probeCtx, token); err != nil {
		code := apperr.CodeOf(err)
		switch code {
		case apperr.CodeProxyUnreachable, apperr.CodeConnFailed, apperr.CodeAuthExpired:
			report.ErrorCode = code
		}
		report.Steps[3].Detail += "；Gmail HTTPS 443 探测未通过：" + err.Error()
		if code == apperr.CodeAuthExpired {
			report.Steps[3].Suggestion = "请在 Google Cloud 项目中启用 Gmail API，并重新授权。"
			report.Summary = report.Steps[3].Suggestion
		}
		return report
	}
	report.OK, report.ErrorCode = true, ""
	report.ResolvedSendMode = string(accounts.SendGmailAPI)
	report.Steps[3].OK, report.Steps[3].Suggestion = true, ""
	report.Steps[3].Detail = "SMTP 端口受限，已自动切换为 Gmail API（HTTPS 443）发信"
	report.Summary = "收件已验证，Gmail HTTPS 发信可用"
	return report
}
