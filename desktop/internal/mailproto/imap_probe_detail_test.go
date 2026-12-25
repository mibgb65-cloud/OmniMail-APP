package mailproto

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestIMAPProbeErrorDetailRedactsTokenAndEncodedSASL(t *testing.T) {
	const token = "fake-oauth-credential"
	cfg := EndpointConfig{Email: "test@example.invalid", AuthMode: "oauth", Secret: token}
	_, payload, _ := NewXOAuth2Client(cfg.Email, token).Start()
	wire := base64.StdEncoding.EncodeToString(payload)
	encodedToken := base64.RawStdEncoding.EncodeToString([]byte(token))
	raw := errors.New("NO [AUTHENTICATIONFAILED] " + token + " " + wire + " " + encodedToken + "\r\n next")
	got := imapProbeErrorDetail(raw, cfg)
	if got != "收件登录验证失败" ||
		strings.Contains(got, token) || strings.Contains(got, wire) || strings.Contains(got, encodedToken) {
		t.Fatalf("IMAP 详情应返回友好中文原因且不能泄漏明文或编码后的授权凭据，实际：%q", got)
	}
}

func TestIMAPProbeErrorDetailBoundsServerText(t *testing.T) {
	raw := errors.New("NO \u202E\x01 " + strings.Repeat("错", maxIMAPProbeDetailRunes))
	got := imapProbeErrorDetail(raw, EndpointConfig{})
	if got != "收件服务器拒绝请求" {
		t.Fatalf("IMAP 详情应返回友好中文原因，实际：%q", got)
	}
	redacted := redactProbeCredentials(raw.Error(), EndpointConfig{})
	bounded := limitProbeDetail(redacted)
	if !strings.HasPrefix(bounded, "NO 错") || !strings.HasSuffix(bounded, "…") ||
		!utf8.ValidString(bounded) || utf8.RuneCountInString(bounded) != maxIMAPProbeDetailRunes {
		t.Fatal("IMAP 脱敏文本应移除控制字符并按 Unicode 字符限制长度")
	}
}
