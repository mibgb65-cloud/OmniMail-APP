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
	"omnimail/internal/security"
)

func TestRefreshRejectedGmailTokenDoesNotReuseUnexpiredToken(t *testing.T) {
	vault, err := security.OpenVault("gmail-refresh-fixture", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if err := r.ParseForm(); err != nil || r.Form.Get("refresh_token") != "fixture-refresh-token" {
			t.Error("Gmail 强制刷新未发送保存的刷新令牌")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"new-access","token_type":"Bearer","expires_in":3600}`)
	}))
	defer server.Close()
	tm := NewTokenManager()
	tm.endpointOverride = map[string]oauth2.Endpoint{
		"gmail": {TokenURL: server.URL, AuthStyle: oauth2.AuthStyleInParams},
	}
	const accountID = "gmail-fixture"
	if err := SaveTokenToVault(vault, accountID, StoredToken{
		Provider: "gmail", ClientID: "fixture.apps.googleusercontent.com", AccessToken: "old-access",
		RefreshToken: "fixture-refresh-token", ExpiryUnixMs: time.Now().Add(time.Hour).UnixMilli(),
	}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if token, err := tm.RefreshRejectedGmailToken(context.Background(), vault, accountID, "old-access"); err != nil || token != "new-access" {
			t.Fatal("未取得刷新后的令牌", err)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("已经轮换的令牌不应再次刷新")
	}
}
