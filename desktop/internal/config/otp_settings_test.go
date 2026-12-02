package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOtpDefaultAndMaskedSettings(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"otpShowCodeInSystemToast":false,"otpCloudflareTokenMasked":"never-keep"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s := LoadProfileSettings(dir)
	if s.OtpExtractEnabled || s.OtpAutoCopyToClipboard || s.OtpShowCodeInSystemToast ||
		!s.OtpMarkReadOnCopy || s.OtpEngine != OtpEngineClairic || s.OtpCloudflareTokenMasked != "" {
		t.Fatal("历史配置中的默认值或显式关闭未保留")
	}
	s.OtpCloudflareTokenMasked = "never-keep"
	if err := SaveProfileSettings(dir, s); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, "settings.json")); strings.Contains(string(raw), "never-keep") {
		t.Fatal("不应持久化凭据显示字段")
	}
}

func TestOtpEndpointBoundaries(t *testing.T) {
	for _, bad := range []string{
		"ftp://example.test/otp", "https://user:pass@example.test", "https://example.test/#",
		"https://example.test/?", "https://example.test/\r\n", "http://example.test:99999/",
		"https://example.test/a\\b", "file:///sensitive", "//example.test",
	} {
		if _, err := NormalizeOtpEndpoint(bad); err == nil {
			t.Errorf("接受了无效网关 %q", bad)
		}
	}
	for _, good := range []string{
		"", "https://example.test/ai", "http://example.test/otp",
		"http://192.168.1.15:8787/clairic", "http://localhost:8787/", "http://127.0.0.1:8787", "http://[::1]:8787",
	} {
		if _, err := NormalizeOtpEndpoint(good); err != nil {
			t.Fatal(err)
		}
	}
	cfg := OtpSettings{OtpCloudflareAccountID: strings.Repeat("a", 32)}
	before := cfg.OtpTokenKey()
	cfg.OtpCloudflareEndpoint = "https://example.test/run"
	if cfg.OtpTokenKey() == before || cfg.OtpTokenKey() == "" {
		t.Fatal("令牌未按目标绑定")
	}
}
