package mailproto

import (
	"net"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/sysproxy"
)

func TestDedicatedProxySkipsLocalMailDiscovery(t *testing.T) {
	previousPolicy, previousLookup := sysproxy.GetActiveProxyPolicy(), lookupMXFn
	sysproxy.SetActiveProxyPolicy(sysproxy.ProxyPolicy{Mode: config.ProxyModeOff})
	lookupMXFn = func(string) ([]*net.MX, error) {
		t.Fatal("专用代理模式不应使用本机 DNS 发现")
		return nil, nil
	}
	t.Cleanup(func() {
		sysproxy.SetActiveProxyPolicy(previousPolicy)
		lookupMXFn = previousLookup
	})
	p := ResolveProviderForProxy("mail@example.test", config.AccountProxy{
		Mode: config.ProxyModeCustom, Protocol: "socks5", Address: "127.0.0.1:1080",
	})
	if p.ID != "imap" || p.DefaultImapHost != "imap.example.test" || p.DefaultSmtpHost != "smtp.example.test" {
		t.Fatalf("专用代理模式只应提供常见主机名建议: %+v", p)
	}
}
