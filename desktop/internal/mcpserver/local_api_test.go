package mcpserver

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

func TestLocalAPITransportScopesAndLifecycle(t *testing.T) {
	prof, _, mgr, _, port := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	if _, err := sess.DB.Exec(`UPDATE messages SET thread_id='thr-normal' WHERE id='m-priv'`); err != nil {
		t.Fatal(err)
	}
	create := func(transport string, scopes ...string) CreateClientKeyResponse {
		t.Helper()
		result, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{
			Name: "Test integration", Transport: transport, Scopes: scopes,
			AllowedAccountIDs: []string{"acc-work"},
		}, mgr.EndpointURL(port))
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	meta := create(TransportAPI)
	body := create(TransportAPI, ScopeReadBody)
	mcp := create(TransportMCP, ScopeReadMeta, ScopeWriteDraft)
	if !strings.HasSuffix(meta.EndpointURL, "/api/v1") {
		t.Fatal("HTTP API 密钥必须返回 API 地址")
	}
	handler := mgr.buildHTTPHandler(port)
	check := func(method, path, token, origin string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, fmt.Sprintf("http://127.0.0.1:%d%s", port, path), nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != want {
			t.Fatalf("%s %s: 状态码 %d，期望 %d", method, path, rr.Code, want)
		}
		if rr.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s 没有禁止缓存", path)
		}
		return rr.Body.String()
	}
	const accounts, messages, thread = "/api/v1/accounts", "/api/v1/messages", "/api/v1/threads/"
	if got := check("GET", accounts, meta.PlainToken, "", http.StatusOK); !strings.Contains(got, "acc-work") ||
		strings.Contains(got, "acc-priv") || strings.Contains(got, "acc-muse") {
		t.Fatal("API 账号列表不符合授权范围")
	}
	if got := check("GET", messages, meta.PlainToken, "", http.StatusOK); !strings.Contains(got, "m-normal") ||
		strings.Contains(got, "m-priv") || strings.Contains(got, `"snippet"`) || strings.Contains(got, "839204") {
		t.Fatal("元数据权限不应返回其他邮箱、正文摘要或验证码")
	}
	if got := check("GET", messages+"?query=839204", meta.PlainToken, "", http.StatusOK); !strings.Contains(got, `"items":[]`) {
		t.Fatal("元数据检索不应匹配仅在正文中的关键词")
	}
	check("GET", messages+"?accountId=acc-priv", meta.PlainToken, "", http.StatusForbidden)
	check("GET", messages+"?limit=51", meta.PlainToken, "", http.StatusBadRequest)
	check("GET", messages+"?limit=1&limit=2", meta.PlainToken, "", http.StatusBadRequest)
	check("GET", messages+"?query=in%3Atrash", meta.PlainToken, "", http.StatusForbidden)
	check("GET", accounts+"?token=not-accepted", "", "", http.StatusUnauthorized)
	check("GET", accounts, meta.PlainToken, "https://example.invalid", http.StatusForbidden)
	check("GET", accounts, mcp.PlainToken, "", http.StatusUnauthorized)
	check("POST", "/mcp", meta.PlainToken, "", http.StatusUnauthorized)
	check("POST", messages, meta.PlainToken, "", http.StatusMethodNotAllowed)
	check("GET", thread+"m-normal", meta.PlainToken, "", http.StatusForbidden)
	check("GET", messages, body.PlainToken, "", http.StatusForbidden)
	if got := check("GET", thread+"m-normal", body.PlainToken, "", http.StatusOK); !strings.Contains(got, `"bodyText"`) ||
		strings.Contains(got, "m-priv") || strings.Contains(got, `"attachments"`) || strings.Contains(got, "<p>") {
		t.Fatal("正文必须按账号隔离，且不返回 HTML 或附件字段")
	}
	check("GET", thread+"m-priv", body.PlainToken, "", http.StatusNotFound)
	check("GET", thread+"m-key", body.PlainToken, "", http.StatusForbidden)
	if got := check("GET", thread+"m-otp", body.PlainToken, "", http.StatusOK); strings.Contains(got, "839204") || !strings.Contains(got, "[REDACTED_CODE]") {
		t.Fatal("HTTP API 正文必须对验证码打码")
	}
	if _, denied := callMcpTool(t, mgr.EndpointURL(port), mcp.PlainToken, "create_draft",
		map[string]any{"mode": "forward", "replyToMailId": "m-normal"}); !denied {
		t.Fatal("没有正文权限的草稿密钥不能通过转发读取原文")
	}
	if _, denied := callMcpTool(t, mgr.EndpointURL(port), mcp.PlainToken, "list_folders", nil); !denied {
		t.Fatal("没有目录权限的密钥不能列出目录统计")
	}
	if err := RevokeClientKey(sess.DB, body.Client.ID); err != nil {
		t.Fatal(err)
	}
	check("GET", thread+"m-normal", body.PlainToken, "", http.StatusUnauthorized)
	pin, err := prof.CreateProfile(profilemgr.CreateProfileRequest{Name: "测试空间", PIN: "246810"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prof.SwitchProfile(pin.ID, "246810"); err != nil {
		t.Fatal(err)
	}
	check("GET", accounts, meta.PlainToken, "", http.StatusConflict)
	sess, err = prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	enabled := true
	if _, err := prof.UpdateAppSettings(config.AppSettingsPatch{McpEnabled: &enabled}); err != nil {
		t.Fatal(err)
	}
	pinKey := create(TransportAPI)
	check("GET", accounts, pinKey.PlainToken, "", http.StatusOK)
	if err := prof.LockProfile(pin.ID); err != nil {
		t.Fatal(err)
	}
	check("GET", accounts, pinKey.PlainToken, "", http.StatusLocked)
}
