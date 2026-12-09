package config

import "testing"

func TestNormalizeProxyEndpoint(t *testing.T) {
	for _, tc := range []struct{ in, protocol, addr string }{
		{"127.0.0.1:7890", "http", "127.0.0.1:7890"},
		{"socks5://[::1]:01080", "socks5", "[::1]:1080"},
		{"HTTP://Proxy.Local:65535", "http", "proxy.local:65535"},
	} {
		got, addr, err := NormalizeProxyEndpoint(ProxyProtoHTTP, tc.in)
		if err != nil || got != tc.protocol || addr != tc.addr {
			t.Errorf("规范化 %q: %q %q %v", tc.in, got, addr, err)
		}
	}
	for _, input := range []string{
		"", ":80", "https://localhost:80", "host:0", "host:65536", "host:-1",
		"host:80\n", "host: 80", "user:password@host:80", "host:80/path",
		"host:80?query", "host:80#", "-host:80", "a..b:80", "host%20:80",
	} {
		if _, _, err := NormalizeProxyEndpoint(ProxyProtoHTTP, input); err == nil {
			t.Errorf("接受非法代理地址 %q", input)
		}
	}
}

func TestProxySettingsDefaultsAndStrictPatch(t *testing.T) {
	dir := t.TempDir()
	loaded := LoadProfileSettings(dir)
	if loaded.ProxyMode != ProxyModeSystem || loaded.ProxyProtocol != ProxyProtoHTTP {
		t.Fatal("旧空间应使用系统代理默认值")
	}
	mode := ProxyModeCustom
	patch := AppSettingsPatch{ProxyMode: &mode}
	if _, err := ResolveProxySettingsPatch(loaded, patch); err == nil {
		t.Fatal("不能保存未配置地址的自定义代理")
	}
	addr := "socks5://localhost:1080"
	patch.ProxyAddress = &addr
	settings, err := ResolveProxySettingsPatch(loaded, patch)
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveProfileSettings(dir, settings); err != nil {
		t.Fatal(err)
	}
	reloaded := LoadProfileSettings(dir)
	if reloaded.ProxyMode != mode || reloaded.ProxyProtocol != ProxyProtoSOCKS5 || reloaded.ProxyAddress != "localhost:1080" {
		t.Fatal("保存后未正确回读规范化的代理配置")
	}
	settings.ProxyAddress = ":0"
	normalizeStoredProxySettings(&settings)
	if settings.ProxyMode != mode || settings.ProxyAddress != "" {
		t.Fatal("损坏的自定义设置必须保持严格模式")
	}
}
