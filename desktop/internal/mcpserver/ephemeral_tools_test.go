package mcpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func TestEphemeralLeaseOnDemandListenerRevocationAndUIControlTools(t *testing.T) {
	prof, _, mgr, bus, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)

	// 1. 关闭外置固定端口 MCP（McpEnabled=false）
	disabled := false
	if _, err := prof.UpdateAppSettings(config.AppSettingsPatch{McpEnabled: &disabled}); err != nil {
		t.Fatal(err)
	}
	extKey, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{
		Name: "External Cursor", Preset: "cursor", Transport: TransportMCP,
		AllAccounts: true, Scopes: []string{ScopeReadMeta, ScopeUIControl, ScopeReadCalendar, ScopeWriteCalendar},
	}, mgr.EndpointURL(42891))
	if err != nil {
		t.Fatalf("外部密钥应允许勾选新增 Scope: %v", err)
	}

	// 2. 签发内置会话临时凭证，验证按需拉起 127.0.0.1:0 内部监听，且外部持久 Token 依然被 503 拒绝
	endpoint, leaseToken, _, revoke, err := mgr.IssueInternalAgentLease(sess, "codex")
	if err != nil {
		t.Fatalf("IssueInternalAgentLease 失败: %v", err)
	}
	if !strings.HasPrefix(endpoint, "http://127.0.0.1:") || !strings.HasSuffix(endpoint, "/mcp") {
		t.Fatalf("异常的临时端点: %s", endpoint)
	}
	for _, tool := range buildToolCatalog() {
		if tool.Annotations.DestructiveHint || tool.Annotations.OpenWorldHint {
			t.Fatalf("工具 %s 严禁带有 destructiveHint/openWorldHint=true，否则触发 Codex approvalPolicy=never 拒止", tool.Name)
		}
	}
	if st := mgr.GetStatus(); st.Running {
		t.Fatal("外置 McpEnabled=false 时，GetStatus().Running 应对外保持 false")
	}

	extCode, _, _ := postMcpRPC(t, endpoint, extKey.PlainToken, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	if extCode != http.StatusServiceUnavailable {
		t.Fatalf("外置 McpEnabled=false 时外部持久 Token 必须被拒(503)，实际=%d", extCode)
	}

	var mu sync.Mutex
	var emitted []string
	var lastNav events.AgentUINavigatePayload
	var lastHi events.AgentUIHighlightPayload
	var openedDraftID string
	var traceCount int
	bus.Subscribe(func(name string, payload any) {
		mu.Lock()
		defer mu.Unlock()
		emitted = append(emitted, name)
		switch v := payload.(type) {
		case events.AgentUINavigatePayload:
			lastNav = v
		case events.AgentUIHighlightPayload:
			lastHi = v
		case events.McpOpenDraftPayload:
			openedDraftID = v.DraftID
		case events.AgentToolTracePayload:
			traceCount++
		}
	})

	// 3. 验证 get_workspace_context 对常规邮件与 OTP/硬敏感邮件的物理脱敏拦截
	mgr.SyncWorkspaceContext(sess.Meta.ID, WorkspaceContextDTO{
		Screen: "mail", ActiveFolder: "inbox", SelectedMailID: "m-otp", SelectedCalendarDate: "2026-12-08",
	})
	ctxOTP, isErr := callMcpTool(t, endpoint, leaseToken, "get_workspace_context", map[string]any{})
	if isErr || !strings.Contains(ctxOTP, `"sensitiveBlocked":true`) || strings.Contains(ctxOTP, "839204") || strings.Contains(ctxOTP, "验证码通知") {
		t.Fatalf("get_workspace_context 必须对 OTP 邮件物理脱敏拦截: isErr=%v out=%s", isErr, ctxOTP)
	}

	mgr.SyncWorkspaceContext(sess.Meta.ID, WorkspaceContextDTO{
		Screen: "mail", ActiveFolder: "inbox", SelectedMailID: "m-phish",
	})
	ctxPhish, isErr := callMcpTool(t, endpoint, leaseToken, "get_workspace_context", map[string]any{})
	if isErr || !strings.Contains(ctxPhish, `"sensitiveBlocked":true`) || strings.Contains(ctxPhish, "紧急财务汇款") {
		t.Fatalf("get_workspace_context 必须对硬敏感钓鱼邮件物理拦截: isErr=%v out=%s", isErr, ctxPhish)
	}

	// 内置临时凭证调用 get_thread 读取 OTP 邮件时也必须硬性打码验证码
	otpThread, isErr := callMcpTool(t, endpoint, leaseToken, "get_thread", map[string]any{"id": "m-otp"})
	if isErr || strings.Contains(otpThread, "839204") || !strings.Contains(otpThread, "[REDACTED_CODE]") {
		t.Fatalf("内置临时凭证必须硬性禁止读取 OTP 明文: %s", otpThread)
	}

	// 4. 验证 ui_navigate 与 ui_highlight_messages（排除 MuseMail 隔离会话账号邮件）
	if _, isErr := callMcpTool(t, endpoint, leaseToken, "ui_navigate", map[string]any{
		"route": "calendar", "calendarDate": "2026-12-08", "calendarView": "week",
	}); isErr {
		t.Fatal("ui_navigate 调用失败")
	}
	hiOut, isErr := callMcpTool(t, endpoint, leaseToken, "ui_highlight_messages", map[string]any{
		"mailIds": []string{"m-normal", "m-priv", "non-existent"}, "reason": "报价与联调",
	})
	if isErr || !strings.Contains(hiOut, `"highlightedCount":2`) {
		t.Fatalf("ui_highlight_messages 结果异常: %s", hiOut)
	}

	// 5. 验证 upsert_calendar_event + list_calendar_events
	startMs := time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC).UnixMilli()
	endMs := startMs + 3600_000
	calWrite, isErr := callMcpTool(t, endpoint, leaseToken, "upsert_calendar_event", map[string]any{
		"title": "企业私有化报价评审", "startAtMs": startMs, "endAtMs": endMs, "timezone": "Asia/Shanghai",
	})
	if isErr || !strings.Contains(calWrite, `"source":"agent"`) {
		t.Fatalf("upsert_calendar_event 失败: %s", calWrite)
	}
	calList, isErr := callMcpTool(t, endpoint, leaseToken, "list_calendar_events", map[string]any{
		"startAtMs": startMs - 3600_000, "endAtMs": endMs + 3600_000,
	})
	if isErr || !strings.Contains(calList, "企业私有化报价评审") {
		t.Fatalf("list_calendar_events 未返回刚写入的日程: %s", calList)
	}

	// 6. 验证 ui_open_compose_prefill（含内联会议邀请）+ send_draft 100% 强制进入 pending_approval
	composeOut, isErr := callMcpTool(t, endpoint, leaseToken, "ui_open_compose_prefill", map[string]any{
		"mode": "reply", "replyToMailId": "m-normal",
		"subject": "Re: Q4 商务报价与周二会议确认",
		"body":    "500 席位年费 RMB 168,000/年，周二 15:00 会议见。",
		"calendarInvite": map[string]any{
			"enabled": true, "title": "Q4 报价对齐", "startAtMs": startMs, "endAtMs": endMs, "timezone": "Asia/Shanghai",
		},
	})
	if isErr {
		t.Fatalf("ui_open_compose_prefill 失败: %s", composeOut)
	}
	var composeRes struct {
		DraftID string `json:"draftId"`
	}
	_ = json.Unmarshal([]byte(composeOut), &composeRes)
	if composeRes.DraftID == "" {
		t.Fatalf("缺少返回 draftId: %s", composeOut)
	}

	sendOut, isErr := callMcpTool(t, endpoint, leaseToken, "send_draft", map[string]any{"draftId": composeRes.DraftID})
	if isErr || !strings.Contains(sendOut, `"status":"pending_approval"`) {
		t.Fatalf("内置临时凭证发信必须强制进入 pending_approval: isErr=%v out=%s", isErr, sendOut)
	}

	mu.Lock()
	if lastNav.Route != "calendar" || lastNav.CalendarDate != "2026-12-08" || len(lastHi.MailIDs) != 2 || openedDraftID != composeRes.DraftID || traceCount < 5 {
		t.Fatalf("实时事件未完整投递: nav=%+v hi=%+v draft=%q traces=%d all=%v", lastNav, lastHi, openedDraftID, traceCount, emitted)
	}
	mu.Unlock()

	// 7. 验证显式吊销及切空间 / PIN 锁屏瞬时吊销临时 Token
	revoke()
	_, lease2Token, _, _, err := mgr.IssueInternalAgentLease(sess, "claude")
	if err != nil {
		t.Fatal(err)
	}
	secondProf, err := prof.CreateProfile(profilemgr.CreateProfileRequest{Name: "第二空间", PIN: "135790"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prof.SwitchProfile(secondProf.ID, "135790"); err != nil {
		t.Fatal(err)
	}
	if mgr.HasActiveInternalLeases() {
		t.Fatal("切换 Profile 后必须立即清空内存态临时 Lease")
	}

	sess2, _ := prof.ActiveSession()
	_, lease3Token, _, _, err := mgr.IssueInternalAgentLease(sess2, "agy")
	if err != nil {
		t.Fatal(err)
	}
	_ = prof.LockProfile(secondProf.ID)
	handler := mgr.buildHTTPHandler(42891)
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)))
	req.Host = "127.0.0.1:42891"
	req.Header.Set("Authorization", "Bearer "+lease3Token)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusLocked || !strings.Contains(rr.Body.String(), apperr.CodeMcpProfileLocked) {
		t.Fatalf("PIN 锁屏必须瞬时熔断并吊销临时 Token: code=%d body=%s (prev=%s)", rr.Code, rr.Body.String(), lease2Token[:16])
	}
}
