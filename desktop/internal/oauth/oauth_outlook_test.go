package oauth

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

const testFakeOutlookClientID = "00000000-1111-2222-3333-444444444444"

func buildFakeIDToken(preferredUser, displayName string) string {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256"}`))
	raw, _ := json.Marshal(map[string]string{
		"preferred_username": preferredUser,
		"name":               displayName,
	})
	return hdr + "." + base64.RawURLEncoding.EncodeToString(raw) + ".sig"
}

func TestOutlookAuthURLAndCallbackPKCEExchange(t *testing.T) {
	mgr := NewManager()
	res0, err := mgr.StartFlow("outlook", testFakeOutlookClientID, func(_ CompletedOAuth, _ error) {})
	if err != nil {
		t.Fatalf("启动 Outlook OAuth 流程失败: %v", err)
	}
	_ = mgr.CancelFlow(res0.FlowID)
	u0, _ := url.Parse(res0.AuthURL)
	if u0.Host != "login.microsoftonline.com" || u0.Path != "/common/oauth2/v2.0/authorize" {
		t.Fatalf("Outlook 授权端点不符: %s", res0.AuthURL)
	}
	q0 := u0.Query()
	if !strings.HasPrefix(q0.Get("redirect_uri"), "http://localhost:") || strings.Count(q0.Get("redirect_uri"), "/") != 2 {
		t.Fatalf("Outlook redirect_uri 必须为无路径后缀的 http://localhost:<port>，实际: %q", q0.Get("redirect_uri"))
	}
	if q0.Get("code_challenge_method") != "S256" || q0.Get("response_mode") != "query" || q0.Get("prompt") != "select_account" {
		t.Fatalf("Outlook PKCE/参数不符: %v", q0)
	}
	if q0.Get("access_type") != "" || q0.Get("client_secret") != "" {
		t.Fatalf("Outlook 严禁携带 Google access_type 或 client_secret: %v", q0)
	}
	for _, wantScope := range []string{"offline_access", OutlookScopeIMAP, OutlookScopeSMTP, "openid", "email", "profile"} {
		if !hasScopeToken(q0.Get("scope"), strings.ToLower(wantScope)) {
			t.Fatalf("Outlook 缺少必需 scope %q: got=%q", wantScope, q0.Get("scope"))
		}
	}

	var gotVerifier, gotScope string
	var sentSecret bool
	tokSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotVerifier = r.PostForm.Get("code_verifier")
		gotScope = r.PostForm.Get("scope")
		sentSecret = r.PostForm.Has("client_secret")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"token_type":    "Bearer",
			"access_token":  "fake-access-ok",
			"refresh_token": "fake-refresh-ok",
			"expires_in":    3600,
			"scope":         OutlookScopeIMAP + " " + OutlookScopeSMTP + " offline_access openid profile email",
			"id_token":      buildFakeIDToken("alice@outlook.com", "Alice"),
		})
	}))
	defer tokSrv.Close()

	mgr.endpointOverride = map[string]oauth2.Endpoint{
		"outlook": {AuthURL: tokSrv.URL + "/authorize", TokenURL: tokSrv.URL + "/token", AuthStyle: oauth2.AuthStyleInParams},
	}
	doneCh := make(chan CompletedOAuth, 1)
	errCh := make(chan error, 1)
	res, err := mgr.StartFlow("outlook", testFakeOutlookClientID, func(done CompletedOAuth, flowErr error) {
		if flowErr != nil {
			errCh <- flowErr
			return
		}
		doneCh <- done
	})
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.CancelFlow(res.FlowID)

	u, _ := url.Parse(res.AuthURL)
	redirectURI := u.Query().Get("redirect_uri")
	state := u.Query().Get("state")
	port := strings.TrimPrefix(redirectURI, "http://localhost:")

	// 1) POST、非根路径与错误 Host 均被拦截，且不得消耗单次消费标记
	postResp, err := http.Post("http://127.0.0.1:"+port+"/", "text/plain", strings.NewReader(""))
	if err != nil || postResp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST 应返回 405: status=%v err=%v", postResp, err)
	}
	_ = postResp.Body.Close()

	reqSub, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:"+port+"/other", nil)
	reqSub.Host = "localhost:" + port
	subResp, err := http.DefaultClient.Do(reqSub)
	if err != nil || subResp.StatusCode != http.StatusNotFound {
		t.Fatalf("非根路径应返回 404: status=%v err=%v", subResp, err)
	}
	_ = subResp.Body.Close()

	badHostResp, err := http.Get("http://127.0.0.1:" + port + "/?state=" + state + "&code=fake-code")
	if err != nil || badHostResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Host=127.0.0.1 应因不匹配 localhost:<port> 返回 400: status=%v err=%v", badHostResp, err)
	}
	_ = badHostResp.Body.Close()

	// 2) 合法 localhost 根路径回调换取 Token（query 不含 scope）
	okReq, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:"+port+"/?state="+url.QueryEscape(state)+"&code=fake-auth-code", nil)
	okReq.Host = "localhost:" + port
	okResp, err := http.DefaultClient.Do(okReq)
	if err != nil || okResp.StatusCode != http.StatusOK {
		t.Fatalf("合法 Outlook 回调失败: status=%v err=%v", okResp, err)
	}
	_, _ = io.ReadAll(okResp.Body)
	_ = okResp.Body.Close()

	select {
	case got := <-doneCh:
		if got.Email != "alice@outlook.com" || got.Token.RefreshToken != "fake-refresh-ok" || gotVerifier == "" || sentSecret {
			t.Fatal("Outlook 兑换应保留身份信息、离线令牌、PKCE，且不能发送客户端密钥")
		}
		if gotScope+" "+OutlookGraphSendScope != u.Query().Get("scope") {
			t.Fatalf("Graph 权限只用于浏览器同意，不得混入 Exchange 令牌兑换：%q", gotScope)
		}
	case flowErr := <-errCh:
		t.Fatalf("预期兑换成功，实际报错: %v", flowErr)
	case <-time.After(3 * time.Second):
		t.Fatal("等待 Outlook onComplete 超时")
	}
}

func TestParseIDTokenClaimsForOutlookPrefersConsumerAliasAndOrgUPN(t *testing.T) {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256"}`))
	// 1) 个人 MSA 账户：claims["email"] 为第三方联系邮箱 @qq.com，preferred_username 为 @outlook.com，必须优先取 @outlook.com
	msaBody, _ := json.Marshal(map[string]string{
		"tid":                MicrosoftConsumerTenantID,
		"email":              "recovery@qq.com",
		"preferred_username": "realbox@outlook.com",
		"name":               "MSA User",
	})
	email, _, tid := parseIDTokenClaimsForProvider("outlook", hdr+"."+base64.RawURLEncoding.EncodeToString(msaBody)+".sig")
	if email != "realbox@outlook.com" || tid != MicrosoftConsumerTenantID {
		t.Fatalf("MSA 账户应优先提取 @outlook.com 地址而非第三方联系邮箱: email=%q tid=%q", email, tid)
	}

	// 2) M365 组织账户：preferred_username (UPN) 优先于显示别名 email，满足 Exchange SASL XOAUTH2 要求
	orgBody, _ := json.Marshal(map[string]string{
		"tid":                "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
		"email":              "alias@brand.example",
		"preferred_username": "staff@tenant.onmicrosoft.com",
	})
	orgEmail, _, _ := parseIDTokenClaimsForProvider("outlook", hdr+"."+base64.RawURLEncoding.EncodeToString(orgBody)+".sig")
	if orgEmail != "staff@tenant.onmicrosoft.com" {
		t.Fatalf("组织账户应优先提取 preferred_username (UPN): got=%q", orgEmail)
	}
}
