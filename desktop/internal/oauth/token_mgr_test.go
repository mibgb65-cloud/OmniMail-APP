package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
)

func TestOutlookScopeValidationAndProviderSpecificMessages(t *testing.T) {
	noRefresh := &oauth2.Token{AccessToken: "fake-acc"}
	if msg := validateExchangedToken("outlook", noRefresh, ""); !strings.Contains(msg, "Outlook") || strings.Contains(msg, "Gmail") {
		t.Fatalf("缺少 RefreshToken 时应给出 Outlook 专属提示: %q", msg)
	}

	onlyOpenID := (&oauth2.Token{AccessToken: "fake-acc", RefreshToken: "fake-rt"}).WithExtra(map[string]any{
		"scope": "openid profile email offline_access",
	})
	msgImap := validateExchangedToken("outlook", onlyOpenID, "")
	if !strings.Contains(msgImap, "Outlook / Microsoft 365 邮件访问权限") || strings.Contains(msgImap, "Gmail") {
		t.Fatalf("缺少 IMAP 权限时提示异常（严禁误报 Gmail）: %q", msgImap)
	}

	noSmtp := (&oauth2.Token{AccessToken: "fake-acc", RefreshToken: "fake-rt"}).WithExtra(map[string]any{
		"scope": OutlookScopeIMAP + " offline_access openid",
	})
	msgSmtp := validateExchangedToken("outlook", noSmtp, "")
	if !strings.Contains(msgSmtp, "Outlook / Microsoft 365 发件权限") || strings.Contains(msgSmtp, "Gmail") {
		t.Fatalf("缺少 SMTP.Send 权限时提示异常: %q", msgSmtp)
	}

	fullTok := (&oauth2.Token{AccessToken: "fake-acc", RefreshToken: "fake-rt"}).WithExtra(map[string]any{
		"scope": OutlookScopeIMAP + " " + OutlookScopeSMTP + " offline_access",
	})
	if got := validateExchangedToken("outlook", fullTok, ""); got != "" {
		t.Fatalf("完整授予 IMAP+SMTP+offline_access 应通过校验，实际: %q", got)
	}
}

func TestTokenManagerOutlookRotationAndInvalidGrantMapping(t *testing.T) {
	dir := t.TempDir()
	vault, err := security.OpenVault("test-oauth", dir)
	if err != nil {
		t.Fatal(err)
	}

	mode := "rotate"
	var gotClientID, gotSecret string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotClientID = r.PostForm.Get("client_id")
		gotSecret = r.PostForm.Get("client_secret")
		w.Header().Set("Content-Type", "application/json")
		if mode == "expired" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error":             "invalid_grant",
				"error_description": "AADSTS700082: interaction_required",
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"token_type":    "Bearer",
			"access_token":  "rotated-access-token",
			"refresh_token": "rotated-refresh-token",
			"expires_in":    3600,
			"scope":         OutlookScopeIMAP + " " + OutlookScopeSMTP,
		})
	}))
	defer srv.Close()

	tm := NewTokenManager()
	tm.endpointOverride = map[string]oauth2.Endpoint{
		"outlook": {AuthURL: srv.URL + "/authorize", TokenURL: srv.URL + "/token", AuthStyle: oauth2.AuthStyleInParams},
	}

	accID := "acc-outlook-1"
	if err := SaveTokenToVault(vault, accID, StoredToken{
		Provider:     "outlook",
		ClientID:     testFakeOutlookClientID,
		AccessToken:  "stale-access",
		RefreshToken: "initial-refresh",
		ExpiryUnixMs: time.Now().Add(-10 * time.Minute).UnixMilli(),
	}); err != nil {
		t.Fatal(err)
	}

	gotAccess, err := tm.GetValidAccessToken(context.Background(), vault, accID, "outlook", "")
	if err != nil || gotAccess != "rotated-access-token" {
		t.Fatalf("自动续期失败: got=%q err=%v", gotAccess, err)
	}
	if gotClientID != testFakeOutlookClientID || gotSecret != "" {
		t.Fatalf("续期应保留已存 ClientID 且不携带 ClientSecret: cid=%q sec=%q", gotClientID, gotSecret)
	}
	rawSaved, _ := vault.Get(VaultOAuthKey(accID))
	var saved StoredToken
	_ = json.Unmarshal([]byte(rawSaved), &saved)
	if saved.RefreshToken != "rotated-refresh-token" || saved.ClientID != testFakeOutlookClientID {
		t.Fatalf("轮换后的 RefreshToken 未原子写回凭据盒: %+v", saved)
	}

	// 验证微软返回 invalid_grant / interaction_required 时映射为 CodeAuthExpired
	mode = "expired"
	saved.ExpiryUnixMs = time.Now().Add(-10 * time.Minute).UnixMilli()
	_ = SaveTokenToVault(vault, accID, saved)
	_, expErr := tm.GetValidAccessToken(context.Background(), vault, accID, "outlook", "")
	if apperr.CodeOf(expErr) != apperr.CodeAuthExpired {
		t.Fatalf("invalid_grant 应映射为 ERR_AUTH_EXPIRED，实际: code=%s err=%v", apperr.CodeOf(expErr), expErr)
	}
}

func TestLoadDotenvFileRespectsExistingEnv(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), ".env.oauth.local")
	content := "OUTLOOK_OAUTH_CLIENT_ID=\"11111111-2222-3333-4444-555555555555\"\nOMNIMAIL_OUTLOOK_CLIENT_ID=99999999-8888-7777-6666-555555555555\n"
	if err := os.WriteFile(envFile, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OUTLOOK_OAUTH_CLIENT_ID", "")
	t.Setenv("OMNIMAIL_OUTLOOK_CLIENT_ID", "preset-from-env")
	if !loadDotenvFile(envFile) {
		t.Fatal("预期读取临时 dotenv 成功")
	}
	if got := os.Getenv("OUTLOOK_OAUTH_CLIENT_ID"); got != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("未注入空白环境变量: got=%q", got)
	}
	if got := os.Getenv("OMNIMAIL_OUTLOOK_CLIENT_ID"); got != "preset-from-env" {
		t.Fatalf("不应覆盖已存在的环境变量: got=%q", got)
	}
}
