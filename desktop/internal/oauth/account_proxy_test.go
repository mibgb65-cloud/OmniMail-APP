package oauth

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

func TestOAuthRefreshDoesNotBypassAccountProxy(t *testing.T) {
	vault, err := security.OpenVault("account-proxy-fixture", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var targetHits, proxyHits atomic.Int32
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"new-access","token_type":"Bearer","expires_in":3600}`)
	}))
	defer tokenServer.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodConnect {
			proxyHits.Add(1)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer proxy.Close()
	tm := NewTokenManager()
	tm.endpointOverride = map[string]oauth2.Endpoint{
		"gmail": {TokenURL: tokenServer.URL, AuthStyle: oauth2.AuthStyleInParams},
	}
	for _, id := range []string{"dedicated", "inherit"} {
		if err := SaveTokenToVault(vault, id, StoredToken{
			Provider: "gmail", ClientID: "fixture.apps.googleusercontent.com", AccessToken: "old-access",
			RefreshToken: "fixture-refresh", ExpiryUnixMs: time.Now().Add(-time.Hour).UnixMilli(),
		}); err != nil {
			t.Fatal(err)
		}
	}
	ctx := sysproxy.WithAccountProxy(context.Background(), config.AccountProxy{
		Mode: config.ProxyModeCustom, Protocol: "http", Address: proxy.Listener.Addr().String(),
	})
	if _, err := tm.GetValidAccessToken(ctx, vault, "dedicated", "gmail", ""); apperr.CodeOf(err) != apperr.CodeProxyUnreachable {
		t.Fatalf("专用代理故障应阻断令牌刷新: %v", err)
	}
	if token, err := tm.GetValidAccessToken(context.Background(), vault, "inherit", "gmail", ""); err != nil || token != "new-access" {
		t.Fatalf("继承账户应正常刷新: %v", err)
	}
	if targetHits.Load() != 1 || proxyHits.Load() != 1 {
		t.Fatalf("令牌请求走错路由: target=%d proxy=%d", targetHits.Load(), proxyHits.Load())
	}
}
