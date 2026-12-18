package mcpserver

import (
	"net/http"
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
