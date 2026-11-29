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
	want := "NO [AUTHENTICATIONFAILED] [REDACTED] [REDACTED] [REDACTED] next"
	if got != want {
		t.Fatal("IMAP 详情必须保留服务端错误码，但不能泄漏明文或编码后的授权凭据")
	}
}

func TestIMAPProbeErrorDetailBoundsServerText(t *testing.T) {
	raw := errors.New("NO \u202E\x01 " + strings.Repeat("错", maxIMAPProbeDetailRunes))
	got := imapProbeErrorDetail(raw, EndpointConfig{})
	if !strings.HasPrefix(got, "NO 错") || !strings.HasSuffix(got, "…") ||
		!utf8.ValidString(got) || utf8.RuneCountInString(got) != maxIMAPProbeDetailRunes {
		t.Fatal("IMAP 详情应移除控制字符并按 Unicode 字符限制长度")
	}
}
