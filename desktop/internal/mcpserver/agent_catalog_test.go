package mcpserver

import (
	"net/http"
	"strings"
	"testing"
)

func TestAgentToolPreviewMatchesLease(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	preview := mgr.AgentTools()
	if mgr.HasActiveInternalLeases() || len(preview) == 0 {
		t.Fatal("浏览工具应仅返回清单")
	}
	endpoint, token, _, revoke, err := mgr.IssueInternalAgentLease(sess, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	code, _, reply := postMcpRPC(t, endpoint, token, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	result, _ := reply["result"].(map[string]any)
	tools, _ := result["tools"].([]any)
	if code != http.StatusOK || len(preview) != len(tools) {
		t.Fatalf("工具目录数量不匹配 %d / %d", len(preview), len(tools))
	}
	checked := false
	for i, raw := range tools {
		data := raw.(map[string]any)
		ann := data["annotations"].(map[string]any)
		if data["name"] != preview[i].Name || ann["readOnlyHint"] != preview[i].ReadOnly {
			t.Fatalf("工具信息不一致 %d", i)
		}
		if data["name"] == "send_draft" {
			checked = preview[i].Approval
		}
	}
	if !checked {
		t.Fatal("发信审批标识缺失")
	}
}

func TestPermissionCatalogMatchesRoutes(t *testing.T) {
	mgr := &Manager{}
	client := internalAgentClient("", "", "", 0)
	client.automated = true
	background := map[string]bool{}
	for _, tool := range mgr.visibleTools(client) {
		background[tool.Name] = true
	}
	client.internalAgent, client.automated = false, false
	external := map[string]bool{}
	for _, tool := range mgr.visibleTools(client) {
		external[tool.Name] = true
	}
	api := 0
	routes := mgr.toolRoutes()
	for _, tool := range mgr.AgentTools() {
		if tool.Background != background[tool.Name] || tool.InternalOnly == external[tool.Name] {
			t.Fatalf("权限预览与实际目录不一致 %s", tool.Name)
		}
		if !tool.InternalOnly {
			key := ClientKeyDTO{AllAccounts: tool.AllAccounts, Scopes: []string{tool.Scope}, SendPolicy: SendPolicyApproval}
			if tool.ExtraScope != "" {
				key.Scopes = append(key.Scopes, tool.ExtraScope)
			}
			if !canCallRoute(key, routes[tool.Name]) {
				t.Fatalf("展示的授权条件不足 %s", tool.Name)
			}
		}
		if tool.HTTP == "" {
			continue
		}
		api++
		path := strings.ReplaceAll(strings.TrimPrefix(tool.HTTP, "GET "), "{id}", "example")
		name, _, err := localAPICall(path, "")
		if err != nil || name != tool.Name || !tool.ReadOnly || !allowedKeyScope(&CreateClientKeyRequest{Transport: TransportAPI}, tool.Scope) {
			t.Fatalf("HTTP 接口与路由不一致 %s", tool.HTTP)
		}
	}
	if api != 3 || len(background) != 28 || len(external) != 36 {
		t.Fatalf("请复核权限目录 HTTP=%d 后台=%d 外部=%d", api, len(background), len(external))
	}
}
