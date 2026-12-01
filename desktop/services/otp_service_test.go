package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
)

func TestOtpTokenUsesProtectedVaultAndDoesNotFollowGateway(t *testing.T) {
	if !security.OSVaultProtectionAvailable() {
		t.Skip("当前系统没有 DPAPI 或 Keychain")
	}
	m := profilemgr.NewManager(&aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}, nil)
	defer m.Close()
	if err := m.InitStartup(); err != nil {
		t.Fatal(err)
	}
	session, err := m.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	svc := NewOtpService(NewMailService(m, nil, nil), nil)
	current, next := "https://first.example.test/ai", "https://second.example.test/ai"
	const token = "fixture-NOT-A-REAL-TOKEN"
	save := func(endpoint *string, value string) config.AppSettings {
		t.Helper()
		settings, err := svc.SaveOtpConfig(SaveOtpConfigRequest{
			OtpSettingsPatch: config.OtpSettingsPatch{OtpCloudflareEndpoint: endpoint}, APIToken: value,
		})
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(settings)
		if strings.Contains(string(raw), token) {
			t.Fatal("返回值含明文令牌")
		}
		return settings
	}
	s := save(&current, token)
	if s.OtpCloudflareTokenMasked == "" || session.OtpToken(s.OtpSettings) != token {
		t.Fatal("保存后令牌没有进入系统凭据盒")
	}
	for _, name := range []string{"settings.json", "secrets.vault"} {
		raw, err := os.ReadFile(filepath.Join(session.ProfileDir, name))
		if err != nil || strings.Contains(string(raw), token) || strings.Contains(string(raw), s.OtpCloudflareTokenMasked) {
			t.Fatal("存盘凭据检查失败", err)
		}
	}
	changed := save(&next, "")
	if changed.OtpCloudflareTokenMasked != "" || session.OtpToken(changed.OtpSettings) != "" {
		t.Fatal("更换网关后不应复用原令牌")
	}
	if _, err := svc.ClearOtpToken(); err != nil || session.OtpToken(s.OtpSettings) != "" {
		t.Fatal("清除令牌未移除已保存目标的凭据", err)
	}
}
