package profilemgr

import (
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/sysproxy"
)

func TestProxyPolicyFollowsProfileAndSavedSettings(t *testing.T) {
	mgr := NewManager(&memBootstrap{state: BootstrapState{
		DataDir: t.TempDir(), Initialized: true, ActiveProfileID: "personal",
	}}, events.NewBus())
	previous := sysproxy.GetActiveProxyPolicy()
	t.Cleanup(func() { sysproxy.SetActiveProxyPolicy(previous) })
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	mode, address := config.ProxyModeCustom, "socks5://127.0.0.1:7890"
	if _, err := mgr.UpdateAppSettings(config.AppSettingsPatch{ProxyMode: &mode, ProxyAddress: &address}); err != nil {
		t.Fatal(err)
	}
	want := sysproxy.ProxyPolicy{Mode: "custom", Protocol: "socks5", Address: "127.0.0.1:7890"}
	if got := sysproxy.GetActiveProxyPolicy(); got != want {
		t.Fatalf("保存未立即生效：%+v", got)
	}
	other, err := mgr.CreateProfile(CreateProfileRequest{Name: "测试空间"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SwitchProfile(other.ID, ""); err != nil {
		t.Fatal(err)
	}
	if got := sysproxy.GetActiveProxyPolicy(); got.Mode != config.ProxyModeSystem || got.Address != "" {
		t.Fatalf("切换空间后保留了旧代理：%+v", got)
	}
	if _, err := mgr.SwitchProfile("personal", ""); err != nil {
		t.Fatal(err)
	}
	if got := sysproxy.GetActiveProxyPolicy(); got != want {
		t.Fatalf("未加载保存过的代理：%+v", got)
	}
}
