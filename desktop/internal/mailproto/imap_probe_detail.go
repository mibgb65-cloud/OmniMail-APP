package mailproto

import (
	"encoding/base64"
	"errors"
	"strings"
	"unicode"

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

	detail := redactProbeCredentials(err.Error(), cfg)
	var failure *imapCommandFailure
	if errors.As(err, &failure) {
		prefix := failure.command
		if failure.route != "" {
			prefix += " / " + string(failure.route)
		}
		detail = "[" + prefix + "] " + detail
	}
	return limitProbeDetail(detail)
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
