package agentharness

import (
	"context"
	"encoding/json"
	"testing"
)

func TestNormalizeAgyToolName(t *testing.T) {
	cases := []struct {
		toolName string
		title    string
		want     string
	}{
		{"", "Run mcp_omnimail_get_workspace_context", "mcp__omnimail__get_workspace_context"},
		{"mcp_omnimail_get_thread", "Run mcp_omnimail_get_thread", "mcp__omnimail__get_thread"},
		{"mcp__omnimail__search_messages", "", "mcp__omnimail__search_messages"},
		{"Read", "Read README.md", "Read"},
	}
	for _, tc := range cases {
		if got := normalizeAgyToolName(tc.toolName, tc.title); got != tc.want {
			t.Fatalf("normalizeAgyToolName(%q, %q) = %q, want %q", tc.toolName, tc.title, got, tc.want)
		}
	}
}

func TestAgyPermissionSelectsOnceOptionAndRespectsAdvancedPolicy(t *testing.T) {
	opts := []struct {
		OptionID string `json:"optionId"`
		Kind     string `json:"kind"`
	}{
		{OptionID: "allow_always", Kind: "allow_always"},
		{OptionID: "allow_once", Kind: "allow_once"},
	}
	if got := pickAgyOptionID(opts, true); got != "allow_once" {
		t.Fatalf("应优先选择一次性允许: %s", got)
	}
	rejects := []struct {
		OptionID string `json:"optionId"`
		Kind     string `json:"kind"`
	}{
		{OptionID: "reject_always", Kind: "reject_always"},
		{OptionID: "reject_once", Kind: "reject_once"},
	}
	if got := pickAgyOptionID(rejects, false); got != "reject_once" {
		t.Fatalf("应优先选择一次性拒绝: %s", got)
	}
	raw, _ := json.Marshal(map[string]any{
		"toolName": "bash_exec", "rawInput": map[string]any{"command": "echo hi"},
		"options": opts,
	})
	allowedSink := &approvalTestSink{decision: PermissionAllowOnce}
	opt, allowed, _, _ := resolveAgyPermissionOption(context.Background(), allowedSink, raw, t.TempDir(), t.TempDir(), true)
	if !allowed || opt != "allow_once" || len(allowedSink.prompts) != 1 || !allowedSink.prompts[0].PerCommand {
		t.Fatalf("开启高级权限后 ACP 命令审批错误: opt=%s allowed=%v prompts=%+v", opt, allowed, allowedSink.prompts)
	}
	rawDeny, _ := json.Marshal(map[string]any{
		"toolName": "bash_exec", "rawInput": map[string]any{"command": "echo hi"},
		"options": rejects,
	})
	denySink := &approvalTestSink{decision: PermissionAllowOnce}
	opt, allowed, _, _ = resolveAgyPermissionOption(context.Background(), denySink, rawDeny, t.TempDir(), t.TempDir(), false)
	if allowed || opt != "reject_once" || len(denySink.prompts) != 0 {
		t.Fatalf("关闭高级权限后命令应直接拒绝: opt=%s allowed=%v prompts=%+v", opt, allowed, denySink.prompts)
	}
}
