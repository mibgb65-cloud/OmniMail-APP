package mailproto

import (
	"errors"
	"strings"

	"github.com/emersion/go-smtp"

	"omnimail/internal/apperr"
	"omnimail/internal/sysproxy"
)

// ClassifyIMAPProbeError 根据服务商、认证方式与原始错误判定 IMAP 探测失败错误码与中文排查指引。
func ClassifyIMAPProbeError(provider, authMode string, err error) (string, string) {
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return apperr.CodeProxyUnreachable, "代理无法建立连接，请检查代理地址、端口和节点"
	}
	raw := ""
	if err != nil {
		raw = redactProbeCredentials(err.Error(), EndpointConfig{})
	}
	return imapAuthAdvice(provider, authMode, raw)
}

func IsOutlookMailboxSessionError(detail string) bool {
	low := strings.ToLower(detail)
	return strings.Contains(low, "user is authenticated but not connected") ||
		strings.Contains(detail, "身份已验证，但暂时无法连接邮箱")
}

func imapAuthAdvice(provider, authMode, detail string) (string, string) {
	low := strings.ToLower(detail)
	if isLikelyNetworkError(low) {
		return apperr.CodeConnFailed, "连接 IMAP 收件服务器超时或网络中断，请检查当前网络或系统代理连通性后重试"
	}
	switch provider {
	case "qq", "netease":
		return apperr.CodeAuthExpired, "IMAP 认证被拒绝：请确认已在网页端开启 IMAP/SMTP 服务，并填写客户端授权码而非网页登录密码"
	case "icloud":
		return apperr.CodeAuthExpired, "IMAP 认证被拒绝：Apple iCloud 必须使用 account.apple.com 生成的 xxxx-xxxx-xxxx-xxxx 应用专用密码"
	case "gmail":
		if authMode == "oauth" {
			return apperr.CodeAuthExpired, "已完成 Google 浏览器授权，但服务器拒绝 IMAP 访问：请确认 Gmail 网页端“设置 → 转发和 POP/IMAP”已启用 IMAP，且授权时已勾选邮件读写权限"
		}
		return apperr.CodeAuthExpired, "IMAP 认证被拒绝：请使用浏览器授权登录，或填写 Google 两步验证生成的 16 位应用专用密码"
	case "outlook":
		if authMode == "oauth" {
			if IsOutlookMailboxSessionError(detail) {
				return apperr.CodeAuthExpired, "微软返回“身份已认证，但未能连接邮箱”。请确认主邮箱地址，并用同一个微软账号重新授权。此错误不代表 IMAP 开关关闭。"
			}
			return apperr.CodeAuthExpired, "Outlook / Microsoft 365 浏览器授权已完成，但收件登录未通过。若尚未开启 IMAP，个人邮箱可在 outlook.live.com“设置 → 邮件 → 转发和 IMAP”开启“允许设备和应用使用 IMAP”，组织邮箱请联系管理员。若已开启，请查看下方诊断详情。"
		}
		return apperr.CodeAuthExpired, "Outlook / Microsoft 365 已停用密码直连 IMAP，请返回使用浏览器授权登录"
	default:
		return apperr.CodeAuthExpired, "IMAP 账号或专用密码校验失败，请核对完整邮箱地址与应用专用密码"
	}
}

func isLikelyNetworkError(lowerErr string) bool {
	for _, kw := range []string{"timeout", "deadline exceeded", "connection refused", "no such host", "eof", "forcibly closed",
		"connection was aborted", "connection reset", "reset by peer", "broken pipe"} {
		if strings.Contains(lowerErr, kw) {
			return true
		}
	}
	return false
}

func smtpAuthAdvice(provider, authMode string, err error) string {
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return "无法通过当前代理连接发件服务器，请检查代理地址、端口和节点"
	}
	if provider == "gmail" && CanFallbackGmailSMTP(err) {
		return "当前网络或代理节点可能屏蔽 SMTP 端口（465/587）。请配置代理、切换支持 SMTP 的节点，或改用支持 HTTPS 443 发信的 Google OAuth 授权。"
	}
	if err != nil && isLikelyNetworkError(strings.ToLower(err.Error())) {
		return "收件已通，但连接发件服务器超时或网络中断，请检查当前网络或系统代理对发件端口的连通性后重试"
	}
	if provider == "outlook" {
		if authMode == "oauth" {
			if IsOutlookSMTPAuthDisabled(err) {
				return "Outlook 已通过收件验证，但微软禁止该邮箱使用 SMTP 发件（535 5.7.139）。此限制与 IMAP 开关无关；组织邮箱可联系管理员核查 Authenticated SMTP。"
			}
			return "Outlook 收件已通，但发件登录被拒绝：请确认在 Outlook 网页端开启客户端 IMAP/SMTP，并在 account.live.com/activity 确认近期登录安全提醒后重试"
		}
		return "Outlook / Hotmail 已停用密码直连发件，请返回使用浏览器授权登录"
	}
	return "收件配置已通，但发件 SMTP 认证失败，请核对发件服务器端口（465 SSL 或 587 STARTTLS）"
}

func probeConnectionCode(err error) string {
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return apperr.CodeProxyUnreachable
	}
	var response *smtp.SMTPError
	if errors.As(err, &response) && (response.Code == 534 || response.Code == 535) {
		return apperr.CodeAuthExpired
	}
	return apperr.CodeConnFailed
}

func probeRouteDetail(route sysproxy.TCPRoute, err error) string {
	reason := friendlyProbeNetReason(err)
	if route == "" {
		return reason
	}
	return string(route) + "：" + reason
}

func friendlyProbeNetReason(err error) string {
	if err == nil {
		return ""
	}
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return "代理无法连接"
	}
	if IsCertVerifyError(err) {
		return "服务器证书不受信任"
	}
	low := strings.ToLower(err.Error())
	switch {
	case strings.Contains(low, "timeout"), strings.Contains(low, "deadline exceeded"):
		return "连接超时"
	case strings.Contains(low, "no such host"):
		return "无法解析服务器地址"
	case strings.Contains(low, "connection refused"):
		return "服务器拒绝连接"
	case strings.Contains(low, "eof"), strings.Contains(low, "connection reset"), strings.Contains(low, "broken pipe"), strings.Contains(low, "aborted"), strings.Contains(low, "forcibly closed"):
		return "连接中断"
	default:
		return "网络连接失败"
	}
}

func friendlySendProbeDetail(err error) string {
	if err == nil {
		return ""
	}
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return "无法通过当前代理连接发件服务器"
	}
	if IsCertVerifyError(err) {
		return "服务器证书不受信任"
	}
	if err != nil && isLikelyNetworkError(strings.ToLower(err.Error())) {
		return "连接超时或网络中断"
	}
	return "发件通道验证未通过"
}

func friendlySMTPProbeDetail(err error) string {
	if err == nil {
		return ""
	}
	if IsOutlookSMTPAuthDisabled(err) {
		return "微软已禁止该邮箱使用 SMTP 发件"
	}
	var response *smtp.SMTPError
	if errors.As(err, &response) {
		if response.Code == 534 || response.Code == 535 {
			return "发件登录验证被拒绝"
		}
		return "发件服务器拒绝请求"
	}
	return friendlySendProbeDetail(err)
}

func IsOutlookSMTPAuthDisabled(err error) bool {
	var response *smtp.SMTPError
	if !errors.As(err, &response) || response.Code != 535 {
		return false
	}
	// go-smtp 会把增强状态码从 Error() 中剥离；优先用结构化响应。
	return response.EnhancedCode == (smtp.EnhancedCode{5, 7, 139}) ||
		strings.Contains(strings.ToLower(response.Message), "smtpclientauthentication is disabled")
}
