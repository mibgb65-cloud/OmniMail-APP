package mcpserver

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestInitializeInstructionsAndDynamicBusinessEnum(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	url := mgr.GetStatus().EndpointURL
	key, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{
		Name: "ext-biz", Preset: "generic", AllAccounts: true, Transport: TransportMCP,
		Scopes: []string{ScopeReadBusiness},
	}, url)
	if err != nil {
		t.Fatal(err)
	}
	code, _, initResp := postMcpRPC(t, url, key.PlainToken, map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{"protocolVersion": McpProtocol20250326, "clientInfo": map[string]any{"name": "test"}},
	})
	if code != http.StatusOK {
		t.Fatalf("initialize 失败: %d", code)
	}
	result := initResp["result"].(map[string]any)
	inst, _ := result["instructions"].(string)
	if !strings.Contains(inst, "严禁编造任何 ID") || !strings.Contains(inst, "list_business_resources") {
		t.Fatalf("initialize 缺少防幻觉 instructions: %q", inst)
	}

	_, _, listResp := postMcpRPC(t, url, key.PlainToken, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	tools := listResp["result"].(map[string]any)["tools"].([]any)
	found := false
	for _, raw := range tools {
		tool := raw.(map[string]any)
		schema := tool["inputSchema"].(map[string]any)
		if schema["additionalProperties"] != false {
			t.Fatalf("工具 %v 缺少 additionalProperties=false", tool["name"])
		}
		if tool["name"] == "read_business_data" {
			found = true
			resProp := schema["properties"].(map[string]any)["resource"].(map[string]any)
			enums := resProp["enum"].([]any)
			joined := ""
			for _, e := range enums {
				joined += "," + e.(string)
			}
			if !strings.Contains(joined, "automations") || strings.Contains(joined, "contacts") || strings.Contains(joined, "drafts") {
				t.Fatalf("动态 resource 枚举与权限不匹配: %s", joined)
			}
		}
	}
	if !found {
		t.Fatal("未找到 read_business_data 工具")
	}
}

func TestManageMailAndTodoTools(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	endpoint, token, _, revoke, err := mgr.IssueInternalAgentLease(sess, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()

	lblOut, failed := callMcpTool(t, endpoint, token, "upsert_label", map[string]any{"name": "财务报销", "color": "#16A34A"})
	if failed {
		t.Fatalf("创建标签失败: %s", lblOut)
	}
	var lblResp struct{ Label struct{ ID string } }
	_ = json.Unmarshal([]byte(lblOut), &lblResp)
	if lblResp.Label.ID == "" {
		t.Fatalf("缺少标签 ID: %s", lblOut)
	}

	// 未知字段（如 deletePermanently）必须被拒绝。
	if _, bad := callMcpTool(t, endpoint, token, "update_messages", map[string]any{"mailIds": []string{"m-normal"}, "deletePermanently": true}); !bad {
		t.Fatal("不应允许未知/永久删除字段")
	}

	out, failed := callMcpTool(t, endpoint, token, "update_messages", map[string]any{
		"mailIds": []string{"m-normal"}, "read": true, "starred": true, "moveToFolder": "archive", "addLabelIds": []string{lblResp.Label.ID},
	})
	if failed || !strings.Contains(out, `"updatedCount":1`) {
		t.Fatalf("整理邮件失败: %s", out)
	}
	var unread, starred int
	var folder string
	if err := sess.DB.QueryRow(`SELECT is_unread, is_starred, folder FROM messages WHERE id='m-normal'`).Scan(&unread, &starred, &folder); err != nil {
		t.Fatal(err)
	}
	if unread != 0 || starred != 1 || folder != "archive" {
		t.Fatalf("邮件状态未更新: unread=%d starred=%d folder=%s", unread, starred, folder)
	}

	if remOut, failed := callMcpTool(t, endpoint, token, "set_reply_reminder", map[string]any{"mailId": "m-normal", "days": 3}); failed || !strings.Contains(remOut, `"days":3`) {
		t.Fatalf("设置未回复提醒失败: %s", remOut)
	}
	if remList, failed := callMcpTool(t, endpoint, token, "read_business_data", map[string]any{"resource": "reply_reminders"}); failed || !strings.Contains(remList, "m-normal") {
		t.Fatalf("读取 reply_reminders 失败: %s", remList)
	}
	if _, failed := callMcpTool(t, endpoint, token, "set_reply_reminder", map[string]any{"mailId": "m-normal", "days": 0}); failed {
		t.Fatal("取消未回复提醒失败")
	}

	start := time.Now().Add(2 * time.Hour).UnixMilli()
	evOut, failed := callMcpTool(t, endpoint, token, "upsert_calendar_event", map[string]any{
		"accountId": "acc-work", "title": "核对季度账单", "startAtMs": start, "endAtMs": start + 3600_000,
	})
	if failed {
		t.Fatalf("创建日程失败: %s", evOut)
	}
	var evResp struct{ UID string }
	_ = json.Unmarshal([]byte(evOut), &evResp)
	if todoOut, failed := callMcpTool(t, endpoint, token, "set_calendar_completed", map[string]any{
		"accountId": "acc-work", "uid": evResp.UID, "completed": true,
	}); failed || !strings.Contains(todoOut, `"completed":true`) {
		t.Fatalf("标记待办完成失败: %s", todoOut)
	}
}

func TestManageSettingsSafetyAndAllowlist(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	endpoint, token, _, revoke, err := mgr.IssueInternalAgentLease(sess, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()

	// 收件规则先 dryRun 预览再保存。
	ruleArgs := map[string]any{
		"name": "合同自动归档", "matchMode": "AND", "accountScope": "acc-work",
		"conditions": []map[string]any{{"field": "subject", "operator": "contains", "value": "合同"}},
		"actions":    []map[string]any{{"type": "archive"}}, "dryRun": true,
	}
	previewOut, failed := callMcpTool(t, endpoint, token, "upsert_inbox_rule", ruleArgs)
	if failed || !strings.Contains(previewOut, `"dryRun":true`) || !strings.Contains(previewOut, `"hitCount":1`) {
		t.Fatalf("收件规则 dryRun 预览失败: %s", previewOut)
	}
	ruleArgs["dryRun"] = false
	if saveOut, failed := callMcpTool(t, endpoint, token, "upsert_inbox_rule", ruleArgs); failed || !strings.Contains(saveOut, "合同自动归档") {
		t.Fatalf("保存收件规则失败: %s", saveOut)
	}

	// 联系人、自动回复与白名单偏好。
	if out, failed := callMcpTool(t, endpoint, token, "upsert_contact", map[string]any{
		"name": "王财务", "email": "finance@partner.example", "company": "示例公司", "vip": true,
	}); failed || !strings.Contains(out, "finance@partner.example") {
		t.Fatalf("保存联系人失败: %s", out)
	}
	if _, bad := callMcpTool(t, endpoint, token, "configure_auto_reply", map[string]any{"enabled": true, "body": ""}); !bad {
		t.Fatal("开启休假自动回复但正文为空时必须拒绝")
	}
	if out, failed := callMcpTool(t, endpoint, token, "configure_auto_reply", map[string]any{
		"enabled": true, "accountId": "acc-work", "startTime": "2026-12-20", "endTime": "2026-12-25", "body": "休假中，稍后回复。",
	}); failed || !strings.Contains(out, `"enabled":true`) {
		t.Fatalf("设置休假自动回复失败: %s", out)
	}
	if out, failed := callMcpTool(t, endpoint, token, "update_business_preferences", map[string]any{
		"undoSendSeconds": 20, "offlineRetentionDays": 180, "threadOrder": "asc", "aiPersonalMemory": "回复简洁正式",
	}); failed || !strings.Contains(out, `"undoSendSeconds":20`) || !strings.Contains(out, `"knowledgeDirBound":false`) {
		t.Fatalf("更新安全业务偏好失败: %s", out)
	}
	// 安全类字段必须严格拒绝。
	for _, forbidden := range []map[string]any{
		{"mcpPort": 12345},
		{"blockRemoteImages": false},
		{"phishingCheckEnabled": false},
		{"agentKnowledgeDir": "C:\\Windows"},
	} {
		if _, bad := callMcpTool(t, endpoint, token, "update_business_preferences", forbidden); !bad {
			t.Fatalf("安全敏感字段未被拦截: %+v", forbidden)
		}
	}
	// 企业通讯录资源可读。
	if out, failed := callMcpTool(t, endpoint, token, "read_business_data", map[string]any{"resource": "enterprise_contacts"}); failed || !strings.Contains(out, `"items":[]`) {
		t.Fatalf("读取 enterprise_contacts 失败: %s", out)
	}
}
