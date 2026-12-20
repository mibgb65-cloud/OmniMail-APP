package mcpserver

import (
	"strings"
	"testing"
)

func TestQueuedAgentWorkspaceIsolatedFromLiveSelection(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	chosen := WorkspaceContextDTO{Screen: "mail", ActiveFolder: "inbox", SelectedMailID: "m-normal"}
	endpoint, token, _, revoke, err := mgr.IssueWorkspaceLease(sess, "codex", "session", "turn", &chosen)
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	chosen.SelectedMailID = "m-otp"
	mgr.SyncWorkspaceContext(sess.Meta.ID, chosen)
	result, failed := callMcpTool(t, endpoint, token, "get_workspace_context", map[string]any{})
	if failed || !strings.Contains(result, `"selectedMailId":"m-normal"`) {
		t.Fatal("排队任务必须沿用入队时的选中项")
	}
	_, privateToken, _, done, err := mgr.IssueWorkspaceLease(sess, "codex", "session", "second", &chosen)
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	mgr.SyncWorkspaceContext(sess.Meta.ID, WorkspaceContextDTO{Screen: "calendar"})
	result, failed = callMcpTool(t, endpoint, privateToken, "get_workspace_context", map[string]any{})
	if failed || !strings.Contains(result, `"sensitiveBlocked":true`) || strings.Contains(result, "m-otp") {
		t.Fatal("固定选中项仍需检查敏感邮件")
	}
	if mgr.GetWorkspaceContext(sess.Meta.ID).Screen != "calendar" {
		t.Fatal("排队任务覆盖了实时视图")
	}
}
