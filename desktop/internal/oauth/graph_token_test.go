package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"omnimail/internal/apperr"
)

func TestGraphRefreshKeepsExchangeTokenSeparateAndRotatesRefresh(t *testing.T) {
	const graph = "fake-graph-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ParseForm() != nil || r.PostForm.Get("scope") != OutlookGraphSendScope+" offline_access" ||
			r.PostForm.Get("client_id") != "fake-client" || r.PostForm.Get("refresh_token") != "fake-refresh" ||
			r.PostForm.Has("client_secret") {
			t.Error("Graph 必须只用自己的发件权限、不复用 Exchange 访问令牌")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": graph, "refresh_token": "fake-rotated", "expires_in": 3600,
			"token_type": "Bearer", "scope": "Mail.Send",
		})
	}))
	defer server.Close()
	tok := StoredToken{ClientID: "fake-client", RefreshToken: "fake-refresh", AccessToken: "fake-exchange-token"}
	if err := refreshGraphToken(context.Background(), server.Client(), server.URL, &tok); err != nil {
		t.Fatal(err)
	}
	if tok.GraphAccessToken != graph || tok.AccessToken != "fake-exchange-token" || tok.RefreshToken != "fake-rotated" {
		t.Fatal("Graph 与 Exchange 访问令牌须隔离，轮换的刷新令牌须保留")
	}
}

func TestGraphRefreshRejectsTokenWithoutExactMailSendScope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"fake","expires_in":3600,"token_type":"Bearer","scope":"Not.Mail.Send"}`))
	}))
	defer server.Close()
	var tok StoredToken
	err := refreshGraphToken(context.Background(), server.Client(), server.URL, &tok)
	if apperr.CodeOf(err) != apperr.CodeAuthExpired || tok.GraphAccessToken != "" {
		t.Fatal("缺少确切的 Graph Mail.Send 权限不能启用发件")
	}
}
