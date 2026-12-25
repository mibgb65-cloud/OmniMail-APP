package mcpserver

import (
	"omnimail/internal/automation"
	"strings"
	"testing"
	"time"
)

func TestRunAutomationToolChecksClientAndEveryMessage(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	endpoint := mgr.GetStatus().EndpointURL
	key := func(scope string) CreateClientKeyResponse {
		cred, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{Name: "工作流", Preset: "codex", AllowedAccountIDs: []string{"acc-work"}, Transport: TransportMCP, Scopes: []string{scope}}, endpoint)
		if err != nil {
			t.Fatal(err)
		}
		return cred
	}
	owner := key(ScopeRunAutomation)
	tools := mgr.visibleTools(owner.Client)
	if len(tools) != 1 || tools[0].Name != "run_automation" || !tools[0].Annotations.OpenWorldHint || !tools[0].Annotations.DestructiveHint {
		t.Fatal(tools)
	}
	for _, tool := range mgr.visibleTools(internalAgentClient("", "", "", 0)) {
		if tool.Name == "run_automation" {
			t.Fatal("内部会话获得执行权限")
		}
	}
	task, err := automation.Save(t.Context(), sess.DB, automation.Task{Name: "汇总", Enabled: true, Workflow: &automation.Workflow{Event: "external", Target: owner.Client.ID, Actions: []automation.Action{{Type: "notify"}}}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	args := map[string]any{"taskId": task.ID, "revision": task.Revision, "mailIds": []string{"m-normal"}}
	deny := func(cred CreateClientKeyResponse) {
		t.Helper()
		if _, failed := callMcpTool(t, endpoint, cred.PlainToken, "run_automation", args); !failed {
			t.Fatal("未授权请求被接受")
		}
	}
	deny(key(ScopeReadMeta))
	deny(key(ScopeRunAutomation))
	args["mailIds"] = []string{"m-normal", "m-priv"}
	deny(owner)
	args["mailIds"] = []string{"m-normal"}
	args["prompt"] = "修改指令"
	deny(owner)
	delete(args, "prompt")
	args["revision"] = 2
	deny(owner)
	args["revision"] = 1
	result, failed := callMcpTool(t, endpoint, owner.PlainToken, "run_automation", args)
	if failed || !strings.Contains(result, "queued") {
		t.Fatal(result)
	}
	history, err := automation.History(t.Context(), sess.DB)
	if err != nil || len(history) != 1 || history[0].Count != 1 || history[0].Manual {
		t.Fatal(history, err)
	}
}
