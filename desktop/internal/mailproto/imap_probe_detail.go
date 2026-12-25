package mailproto

import (
	"encoding/base64"
	"errors"
	"strings"
	"unicode"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

const maxIMAPProbeDetailRunes = 384

// 阶段和路径仅加入探测报告，不改变现有同步错误文案或错误类型判定。
type imapCommandFailure struct {
	command string
	route   sysproxy.TCPRoute
	cause   error
}

func (e *imapCommandFailure) Error() string { return e.cause.Error() }
func (e *imapCommandFailure) Unwrap() error { return e.cause }

func imapProbeErrorDetail(err error, cfg EndpointConfig) string {
	if err == nil {
		return ""
	}
	redacted := redactProbeCredentials(err.Error(), cfg)
	reason := friendlyIMAPProbeReason(err, redacted)
	parts := make([]string, 0, 3)
	var failure *imapCommandFailure
	if errors.As(err, &failure) {
		if label := imapCommandStageLabel(failure.command); label != "" {
			parts = append(parts, label)
		}
		if failure.route != "" {
			parts = append(parts, string(failure.route))
		}
	}
	parts = append(parts, reason)
	return limitProbeDetail(strings.Join(parts, " · "))
}

func imapCommandStageLabel(command string) string {
	cmd := strings.ToUpper(strings.TrimSpace(command))
	switch {
	case cmd == "GREETING":
		return "建立连接"
	case cmd == "SELECT":
		return "打开收件箱"
	case cmd == "LIST":
		return "读取文件夹"
	case cmd == "LOGIN", strings.HasPrefix(cmd, "AUTHENTICATE"):
		return "登录验证"
	default:
		return ""
	}
}

func friendlyIMAPProbeReason(err error, redacted string) string {
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return "代理无法连接"
	}
	if IsCertVerifyError(err) {
		return "服务器证书不受信任"
	}
	if IsOutlookMailboxSessionError(redacted) {
		return "身份已验证，但暂时无法连接邮箱"
	}
	low := strings.ToLower(redacted)
	if isLikelyNetworkError(low) {
		return "连接超时或网络中断"
	}
	for _, kw := range []string{"authenticationfailed", "login failed", "authenticate failed", "invalid credentials", "bad credentials", "application-specific password"} {
		if strings.Contains(low, kw) {
			return "收件登录验证失败"
		}
	}
	if strings.HasPrefix(low, "imap: no ") || strings.HasPrefix(low, "no ") || strings.HasPrefix(low, "bad ") {
		return "收件服务器拒绝请求"
	}
	return "收件服务连接异常"
}

func redactProbeCredentials(raw string, cfg EndpointConfig) string {
	secret := strings.TrimSpace(cfg.Secret)
	if cfg.AuthMode != "oauth" {
		secret = NormalizeAccountSecret(cfg.Provider, cfg.Email, cfg.Secret)
	}
	if secret != "" {
		// 服务端可能无字段名回显凭据或 SASL 数据，不能只依赖按字段脱敏的通用规则。
		var payload []byte
		if cfg.AuthMode == "oauth" {
			_, payload, _ = NewXOAuth2Client(cfg.LoginUser(), secret).Start()
		} else {
			payload = []byte("\x00" + cfg.LoginUser() + "\x00" + secret)
		}
		for _, value := range [][]byte{payload, []byte(secret)} {
			raw = strings.ReplaceAll(raw, base64.StdEncoding.EncodeToString(value), "[REDACTED]")
			raw = strings.ReplaceAll(raw, base64.RawStdEncoding.EncodeToString(value), "[REDACTED]")
		}
		raw = strings.ReplaceAll(raw, secret, "[REDACTED]")
	}
	detail := security.RedactSensitive(raw)
	detail = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, detail)
	return strings.Join(strings.Fields(detail), " ")
}

func limitProbeDetail(detail string) string {
	if runes := []rune(detail); len(runes) > maxIMAPProbeDetailRunes {
		return string(runes[:maxIMAPProbeDetailRunes-1]) + "…"
	}
	return detail
}
