package oauth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestOutlookMailboxCompatibilityFlow(t *testing.T) {
	const mailbox = "work@company.example"
	wantScopes := strings.Join(outlookMailScopes(), " ")
	mgr := NewManager()
	tokenForm := make(chan url.Values, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ParseForm() != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		tokenForm <- r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"token_type": "Bearer", "access_token": "fake-access",
			"refresh_token": "fake-refresh", "scope": wantScopes, "expires_in": 3600,
		})
	}))
	defer srv.Close()
	mgr.endpointOverride = map[string]oauth2.Endpoint{
		"outlook": {AuthURL: srv.URL + "/authorize", TokenURL: srv.URL + "/token", AuthStyle: oauth2.AuthStyleInParams},
	}
	completed := make(chan CompletedOAuth, 1)
	failures := make(chan error, 1)
	res, err := mgr.StartFlowWithProgress("outlook", testFakeOutlookClientID, " Work@Company.Example ", nil, func(done CompletedOAuth, err error) {
		if err != nil {
			failures <- err
			return
		}
		completed <- done
	})
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.CancelFlow(res.FlowID)
	authURL, err := url.Parse(res.AuthURL)
	if err != nil {
		t.Fatal(err)
	}
	q := authURL.Query()
	if q.Get("login_hint") != mailbox || q.Get("scope") != wantScopes+" "+OutlookGraphSendScope || q.Get("code_challenge_method") != "S256" {
		t.Fatal("兼容授权应提示选用显式邮箱，并仅申请收发邮件权限与 PKCE")
	}
	redirectHost := strings.TrimPrefix(q.Get("redirect_uri"), "http://")
	port := strings.TrimPrefix(redirectHost, "localhost:")
	callback := url.Values{"state": {q.Get("state")}, "code": {"fake-code"}}
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:"+port+"/?"+callback.Encode(), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = redirectHost
	client := http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	select {
	case done := <-completed:
		if done.Email != mailbox || done.DisplayName != "" {
			t.Fatal("未返回 ID Token 时也应使用用户确认的地址进行协议核验")
		}
		form := <-tokenForm
		if form.Get("scope") != wantScopes || form.Get("code_verifier") == "" || form.Has("client_secret") {
			t.Fatal("兑换必须重申邮件权限并使用 PKCE，不得使用客户端密钥")
		}
	case err := <-failures:
		t.Fatal(err)
	case <-time.After(4 * time.Second):
		t.Fatal("等待本地 OAuth 回调超时")
	}
}

func TestOutlookMailboxHintValidation(t *testing.T) {
	for _, raw := range []string{
		"a@\r\noutlook.com", "Address <a@outlook.com>", "a@-outlook.com",
		"a@outlook", "a@outlook.com.", "ü@outlook.com", "K@outlook.com",
		strings.Repeat("a", 65) + "@outlook.com", strings.Repeat("a", 161),
	} {
		if _, err := normalizeOutlookMailboxHint("outlook", raw); err == nil {
			t.Errorf("应拒绝无效邮箱格式：%q", raw)
		}
	}
	if _, err := normalizeOutlookMailboxHint("gmail", "test@gmail.example"); err == nil {
		t.Fatal("显式邮箱兼容路径只允许 Outlook")
	}
}
