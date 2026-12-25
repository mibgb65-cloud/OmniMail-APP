package mcpserver

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/automation"
)

func TestAssistantAutomationWorkspaceLease(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	url, token, _, revoke, err := mgr.IssueInternalAgentTurnLease(sess, "codex", "interactive", "turn-one")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	query := map[string]any{"section": "tasks"}
	args := map[string]any{"changes": `{"name":"收件整理","workflow":{"event":"received","actions":[{"type":"star"}]}}`}
	for _, want := range []string{"pending_review", "already_submitted"} {
		text, failed := callMcpTool(t, url, token, "configure_automation", args)
		if failed || !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
	tasks, err := automation.List(t.Context(), sess.DB)
	if err != nil || len(tasks) != 1 || tasks[0].Enabled || tasks[0].ProposedBy == "" {
		t.Fatal(tasks, err)
	}
	task := tasks[0]
	task.Enabled = true
	task, err = automation.Save(t.Context(), sess.DB, task, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if text, failed := callMcpTool(t, url, token, "read_automations", query); failed || !strings.Contains(text, task.ID) {
		t.Fatal(text)
	}
	args = map[string]any{"changes": `{"workflow":{"delay":12}}`, "taskId": task.ID, "revision": task.Revision}
	if text, failed := callMcpTool(t, url, token, "configure_automation", args); failed || !strings.Contains(text, "pending_review") {
		t.Fatal(text)
	}
	tasks, err = automation.List(t.Context(), sess.DB)
	if err != nil || len(tasks) != 2 || tasks[0].Edit == nil || tasks[0].Edit.ID != task.ID || tasks[0].Workflow.Delay != 12 || tasks[1].Workflow.Delay != 0 || !tasks[1].Enabled {
		t.Fatal(tasks, err)
	}
	background := WorkspaceContextDTO{Automated: true, Screen: "mail"}
	bgURL, bgToken, _, stop, err := mgr.IssueWorkspaceLease(sess, "codex", "workflow", "background", &background)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	externalURL := mgr.GetStatus().EndpointURL
	key, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{Name: "Local", Preset: "codex", AllAccounts: true, Transport: TransportMCP, Scopes: []string{ScopeProposeAutomation, ScopeReadBusiness}}, externalURL)
	if err != nil {
		t.Fatal(err)
	}
	for tool, data := range map[string]map[string]any{"read_automations": query, "configure_automation": args} {
		if _, failed := callMcpTool(t, bgURL, bgToken, tool, data); !failed {
			t.Fatal("后台可操作自动化", tool)
		}
		if _, failed := callMcpTool(t, externalURL, key.PlainToken, tool, data); !failed {
			t.Fatal("外部可操作内置配置", tool)
		}
	}
	args["enabled"] = true
	if _, failed := callMcpTool(t, url, token, "configure_automation", args); !failed {
		t.Fatal("允许未声明的启用操作")
	}
}

func TestAssistantNestedRuleConditions(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	url, token, _, revoke, err := mgr.IssueInternalAgentLease(sess, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	group := map[string]any{"mode": "OR", "children": []map[string]any{
		{"field": "subject", "operator": "contains", "value": "合同"},
		{"field": "subject", "operator": "contains", "value": "报价"},
	}}
	rule := map[string]any{
		"name": "业务来信", "accountScope": "acc-work", "dryRun": true,
		"conditions": []map[string]any{group, {"field": "subject", "operator": "contains", "value": "已作废", "negate": true}},
		"actions":    []map[string]any{{"type": "record"}},
	}
	if out, failed := callMcpTool(t, url, token, "upsert_inbox_rule", rule); failed || !strings.Contains(out, `"hitCount":1`) {
		t.Fatal(out)
	}
	group["children"] = []map[string]any{}
	if _, failed := callMcpTool(t, url, token, "upsert_inbox_rule", rule); !failed {
		t.Fatal("不应接受空子组")
	}
}
