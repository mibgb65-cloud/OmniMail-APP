package mcpserver

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/automation"
)

func TestPluginTaskNeedsReview(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	url := mgr.GetStatus().EndpointURL
	makeKey := func(scope string) string {
		key, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{Name: "Local", Preset: "codex", AllowedAccountIDs: []string{"acc-work"}, Transport: TransportMCP, Scopes: []string{scope}}, url)
		if err != nil {
			t.Fatal(err)
		}
		return key.PlainToken
	}
	args := map[string]any{"name": "周报", "prompt": "提取重点", "cadence": "mail", "sender": "reports@example.org"}
	if _, failed := callMcpTool(t, url, makeKey(ScopeReadMeta), "propose_automation", args); !failed {
		t.Fatal("普通授权不可提交")
	}
	token := makeKey(ScopeProposeAutomation)
	args["accountId"] = "acc-priv"
	if _, failed := callMcpTool(t, url, token, "propose_automation", args); !failed {
		t.Fatal("越过收件账户")
	}
	delete(args, "accountId")
	args["enabled"] = true
	if _, failed := callMcpTool(t, url, token, "propose_automation", args); !failed {
		t.Fatal("插件直接启动了任务")
	}
	delete(args, "enabled")
	for _, state := range []string{"pending_review", "already_submitted"} {
		result, failed := callMcpTool(t, url, token, "propose_automation", args)
		if failed || !strings.Contains(result, state) {
			t.Fatal("提交或重试未得到预期状态", result)
		}
	}
	list, err := automation.List(t.Context(), sess.DB)
	if err != nil || len(list) != 1 || list[0].Enabled || list[0].ProposedBy != "Local" || list[0].AccountID != "acc-work" {
		t.Fatal(list, err)
	}
	item := list[0]
	item.Enabled = true
	if _, err = automation.Save(t.Context(), sess.DB, item, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, failed := callMcpTool(t, url, token, "propose_automation", args); failed {
		t.Fatal("重试失败")
	}
	list, err = automation.List(t.Context(), sess.DB)
	if err != nil || len(list) != 1 || !list[0].Enabled || list[0].ProposedBy != "" {
		t.Fatal("重试更改了现有任务")
	}
}

func TestBackgroundCannotScheduleOrTakeOverUI(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	snapshot := WorkspaceContextDTO{Automated: true, Screen: "mail"}
	endpoint, token, _, revoke, err := mgr.IssueWorkspaceLease(sess, "codex", "session", "turn", &snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	if _, failed := callMcpTool(t, endpoint, token, "get_workspace_context", map[string]any{}); failed {
		t.Fatal("无法读取工作台")
	}
	for _, tool := range []string{"ui_navigate", "propose_automation"} {
		if _, failed := callMcpTool(t, endpoint, token, tool, map[string]any{"route": "mail", "name": "test", "cadence": "daily", "localTime": "10:00", "prompt": "test"}); !failed {
			t.Fatal(tool)
		}
	}
}
