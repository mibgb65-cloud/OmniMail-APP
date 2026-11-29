package mailproto

import (
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
)

// ClassifyIMAPProbeError 根据服务商、认证方式与原始错误判定 IMAP 探测失败错误码与中文排查指引。
func ClassifyIMAPProbeError(provider, authMode string, err error) (string, string) {
	return imapAuthAdvice(provider, authMode, err)
}

func imapAuthAdvice(provider, authMode string, err error) (string, string) {
	raw := ""
	if err != nil {
		raw = strings.TrimSpace(security.RedactSensitive(err.Error()))
	}
	low := strings.ToLower(raw)
	if isLikelyNetworkError(low) {
		return apperr.CodeConnFailed, "连接 IMAP 收件服务器超时或网络中断（" + raw + "），请检查当前网络或系统代理连通性后重试"
	}
	switch provider {
	case "qq", "netease":
		return apperr.CodeAuthExpired, "IMAP 认证被拒绝：请确认已在网页端开启 IMAP/SMTP 服务，并填写客户端授权码而非网页登录密码"
	case "icloud":
		return apperr.CodeAuthExpired, "IMAP 认证被拒绝：Apple iCloud 必须使用 account.apple.com 生成的 xxxx-xxxx-xxxx-xxxx 应用专用密码"
	case "gmail":
		if authMode == "oauth" {
			return apperr.CodeAuthExpired, "已完成 Google 浏览器授权，但服务端拒绝 IMAP 访问：请确认 Gmail 网页端「设置 → 转发和 POP/IMAP」已启用 IMAP，且授权时已勾选邮件读写权限"
		}
		return apperr.CodeAuthExpired, "IMAP 认证被拒绝：请使用浏览器 OAuth 授权，或填写 Google 两步验证生成的 16 位应用专用密码"
	case "outlook":
		if authMode == "oauth" {
			return apperr.CodeAuthExpired, "已完成 Outlook / Microsoft 365 浏览器授权，但服务端拒绝客户端 IMAP 登录：新注册或个人邮箱请前往 outlook.live.com「设置 → 邮件 → 转发和 IMAP」开启「允许设备和应用使用 IMAP」（首次使用请先进入网页收件箱激活），组织邮箱请联系管理员开启 IMAP 权限"
		}
		return apperr.CodeAuthExpired, "Outlook / Microsoft 365 已停用密码直连 IMAP，请返回使用浏览器 OAuth 2.0 授权接入"
	default:
		return apperr.CodeAuthExpired, "IMAP 账号或专用密码校验失败，请核对完整邮箱地址与应用专用密码"
	}
}

func isLikelyNetworkError(lowerErr string) bool {
	for _, kw := range []string{"timeout", "deadline exceeded", "connection refused", "no such host", "eof", "forcibly closed", "reset by peer"} {
		if strings.Contains(lowerErr, kw) {
			return true
		}
	}
	return false
}

func smtpAuthAdvice(provider, authMode string, err error) string {
	raw := ""
	if err != nil {
		raw = strings.TrimSpace(security.RedactSensitive(err.Error()))
	}
	low := strings.ToLower(raw)
	if isLikelyNetworkError(low) {
		return "收件已通，但连接 SMTP 发件服务器超时或网络中断（" + raw + "），请检查当前网络或系统代理对发信端口的连通性后重试"
	}
	if provider == "outlook" {
		if authMode == "oauth" {
			if strings.Contains(low, "5.7.139") || strings.Contains(low, "smtpclientauthentication") {
				return "Outlook 收件已通，但服务端返回 535 5.7.139（已禁用客户端 SMTP 认证）：个人邮箱请打开 outlook.live.com「设置 → 邮件 → 转发和 IMAP」开启客户端访问；组织邮箱请联系管理员开启 Authenticated SMTP"
			}
			return "Outlook 收件已通但 SMTP 发件认证被拒绝（" + raw + "）：请确认在 Outlook 网页端开启客户端 IMAP/SMTP，并在 account.live.com/activity 确认近期登录安全提醒后重试"
		}
		return "Outlook / Hotmail 已停用基本密码发信，请返回使用浏览器 OAuth 2.0 授权接入"
	}
	return "收件配置已通，但发件 SMTP 认证失败，请核对发件服务器端口（465 SSL 或 587 STARTTLS）"
}
