package oauth

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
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

func TestLoopbackCallbackFlushesFullHTMLAndChecksMailScope(t *testing.T) {
	mgr := NewManager()
	errCh := make(chan error, 1)
	res, err := mgr.StartFlow("gmail", "test-public-client-id.apps.googleusercontent.com", func(_ CompletedOAuth, flowErr error) {
		errCh <- flowErr
	})
	if err != nil {
		t.Fatalf("启动流程失败: %v", err)
	}
	defer mgr.CancelFlow(res.FlowID)

	authU, err := url.Parse(res.AuthURL)
	if err != nil {
		t.Fatal(err)
	}
	redirectURI := authU.Query().Get("redirect_uri")
	state := authU.Query().Get("state")

	// 复现用户仅返回 openid email profile（未勾选 https://mail.google.com/）时的真实浏览器请求：
	// 必须完整返回 HTTP 200 HTML 页面，严禁提前掐断连接导致 ERR_CONNECTION_REFUSED。
	cbURL := redirectURI + "?state=" + url.QueryEscape(state) + "&code=fake-code&scope=" + url.QueryEscape("email profile openid")
	resp, err := http.Get(cbURL)
	if err != nil {
		t.Fatalf("浏览器请求本地回调不应发生连接重置或拒绝: %v", err)
	}
	rawBody, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("读取回调 HTML 响应体失败: %v", err)
	}
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(rawBody), "Gmail 邮件访问权限") {
		t.Fatalf("回调页面状态或提示不符合预期: status=%d body=%s", resp.StatusCode, string(rawBody))
	}

	select {
	case cbErr := <-errCh:
		if cbErr == nil || !strings.Contains(cbErr.Error(), "Gmail 邮件访问权限") {
			t.Fatalf("onComplete 应收到缺少邮件权限的明确错误，实际: %v", cbErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("等待 onComplete 回调超时")
	}
}

func TestGoogleClientSecretPairsOnlyWithMatchingBuiltInOrEnvClientID(t *testing.T) {
	origID, origSec := googleClientID, googleClientSecret
	defer func() {
		googleClientID = origID
		googleClientSecret = origSec
	}()

	t.Setenv("GOOGLE_OAUTH_CLIENT_ID", "")
	t.Setenv("GOOGLE_OAUTH_CLIENT_SECRET", "")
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

func TestStartFlowReplacesStalePendingFlowForSameProvider(t *testing.T) {
	mgr := NewManager()
	fakeOutlookCID := "00000000-1111-2222-3333-444444444444"
	fakeGmailCID := "test-public-client-id.apps.googleusercontent.com"

	firstOutlook, err := mgr.StartFlow("outlook", fakeOutlookCID, func(_ CompletedOAuth, _ error) {})
	if err != nil {
		t.Fatalf("首次启动 Outlook 监听失败: %v", err)
	}
	gmailFlow, err := mgr.StartFlow("gmail", fakeGmailCID, func(_ CompletedOAuth, _ error) {})
	if err != nil {
		t.Fatalf("启动 Gmail 监听失败: %v", err)
	}
	defer mgr.CancelFlow(gmailFlow.FlowID)

	u1, _ := url.Parse(firstOutlook.AuthURL)
	firstPort := strings.TrimPrefix(u1.Query().Get("redirect_uri"), "http://localhost:")

	secondOutlook, err := mgr.StartFlow("outlook", fakeOutlookCID, func(_ CompletedOAuth, _ error) {})
	if err != nil {
		t.Fatalf("二次启动同服务商 Outlook 监听失败: %v", err)
	}
	defer mgr.CancelFlow(secondOutlook.FlowID)

	mgr.mu.Lock()
	_, hasFirst := mgr.flows[firstOutlook.FlowID]
	_, hasSecond := mgr.flows[secondOutlook.FlowID]
	_, hasGmail := mgr.flows[gmailFlow.FlowID]
	mgr.mu.Unlock()
	if hasFirst || !hasSecond || !hasGmail {
		t.Fatalf("同 provider 旧 flow 应被清理且不影响其他 provider: first=%v second=%v gmail=%v", hasFirst, hasSecond, hasGmail)
	}

	if resp, dialErr := http.Get("http://127.0.0.1:" + firstPort + "/"); dialErr == nil {
		_ = resp.Body.Close()
		t.Fatalf("旧 pendingFlow 监听端口 %s 应已释放关闭", firstPort)
	}
}
