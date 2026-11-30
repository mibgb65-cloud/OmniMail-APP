package sysproxy

import (
	"net/url"
	"testing"
)

func TestResolveWithSourcesAndBypass(t *testing.T) {
	noEnv := func(string) string { return "" }
	winProxy := func() (systemProxyConfig, bool) {
		return systemProxyConfig{
			Enabled:  true,
			Server:   "127.0.0.1:10808",
			Override: "<local>;localhost;127.*;192.168.*",
		}, true
	}

	extURL, _ := url.Parse("https://oauth2.googleapis.com/token")
	got, err := resolveWithSources(extURL, noEnv, winProxy)
	if err != nil || got == nil || got.Host != "127.0.0.1:10808" {
		t.Fatalf("外部域名应命中系统代理 127.0.0.1:10808，实际: %+v err=%v", got, err)
	}

	loopURL, _ := url.Parse("http://127.0.0.1:62716/oauth/callback")
	bypassed, err := resolveWithSources(loopURL, noEnv, winProxy)
	if err != nil || bypassed != nil {
		t.Fatalf("本地 127.0.0.1 回调必须绕过代理，实际: %+v err=%v", bypassed, err)
	}
}
