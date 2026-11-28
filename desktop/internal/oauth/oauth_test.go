package oauth

import (
	"encoding/base64"
	"testing"
)

func TestParseIDTokenClaimsAndLoopbackLifecycle(t *testing.T) {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256"}`))
	body := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"xinghe@gmail.com","name":"陆星河"}`))
	email, name := parseIDTokenClaims(hdr + "." + body + ".sig")
	if email != "xinghe@gmail.com" || name != "陆星河" {
		t.Fatalf("解析 ID Token 失败: email=%q name=%q", email, name)
	}

	mgr := NewManager()
	res, err := mgr.StartFlow("gmail", "test-public-client-id.apps.googleusercontent.com", func(_ CompletedOAuth, _ error) {})
	if err != nil {
		t.Fatalf("启动本地 PKCE 监听失败: %v", err)
	}
	if res.FlowID == "" || res.AuthURL == "" {
		t.Fatalf("返回授权信息为空: %+v", res)
	}
	if err := mgr.CancelFlow(res.FlowID); err != nil {
		t.Fatalf("取消 OAuth 流程释放端口失败: %v", err)
	}
}

func TestGoogleClientSecretPairsOnlyWithMatchingBuiltInOrEnvClientID(t *testing.T) {
	origID, origSec := googleClientID, googleClientSecret
	defer func() {
		googleClientID = origID
		googleClientSecret = origSec
	}()

	t.Setenv("OMNIMAIL_GOOGLE_CLIENT_ID", "")
	t.Setenv("OMNIMAIL_GOOGLE_CLIENT_SECRET", "")
	googleClientID = "builtin-demo.apps.googleusercontent.com"
	googleClientSecret = "GOCSPX-unit-test-placeholder"

	if got := ResolveClientID("gmail", ""); got != googleClientID {
		t.Fatalf("期望回退编译期内置 ClientID，实际: %q", got)
	}
	cfgOfficial, err := buildOAuthConfig("gmail", googleClientID, "http://127.0.0.1:8080/oauth/callback")
	if err != nil || cfgOfficial.ClientSecret != googleClientSecret {
		t.Fatalf("官方内置 ClientID 应携带配对 ClientSecret: %+v err=%v", cfgOfficial, err)
	}
	cfgCustom, err := buildOAuthConfig("gmail", "custom-user.apps.googleusercontent.com", "http://127.0.0.1:8080/oauth/callback")
	if err != nil || cfgCustom.ClientSecret != "" {
		t.Fatalf("用户自定义 ClientID 严禁附带内置官方 ClientSecret: %+v err=%v", cfgCustom, err)
	}
}
