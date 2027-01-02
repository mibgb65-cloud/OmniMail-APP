package mcpserver

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/automation"
)

func TestBackgroundWorkspaceAccessAndReceipts(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	task, err := automation.Save(t.Context(), sess.DB, automation.Task{Name: "整理", Prompt: "分析", Cadence: "daily", LocalTime: "09:00"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err = automation.RunNow(t.Context(), sess.DB, task.ID, task.Revision, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	job, err := automation.Claim(t.Context(), sess.DB, "")
	if err != nil || job == nil {
		t.Fatal(err)
	}
	receipt := func(state string) automation.Receipt {
		t.Helper()
		record, err := automation.SessionRun(t.Context(), sess.DB, job.Session.ID)
		if err != nil || record == nil || len(record.Receipts) != 1 || record.Receipts[0].State != state {
			t.Fatal(record, err)
		}
		return record.Receipts[0]
	}
	for _, access := range []string{"read", "write"} {
		snap := WorkspaceContextDTO{Automated: true, Screen: "mail", TaskAccess: access}
		url, key, _, stop, err := mgr.IssueWorkspaceLease(sess, "codex", job.Session.ID, job.TurnID, &snap)
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		if text, failed := callMcpTool(t, url, key, "list_accounts", map[string]any{}); failed {
			t.Fatal(text)
		}
		if _, failed := callMcpTool(t, url, key, "configure_automation", map[string]any{"changes": `{"name":"test","workflow":{"event":"received","actions":[{"type":"star"}]}}`}); !failed {
			t.Fatal("后台可发起提案")
		}
		text, failed := callMcpTool(t, url, key, "create_draft", map[string]any{"mode": "reply", "replyToMailId": "m-normal", "body": "本地草稿测试"})
		if failed != (access == "read") {
			t.Fatal(text)
		}
		if failed {
			continue
		}
		draft := receipt("draft")
		if text, failed = callMcpTool(t, url, key, "create_draft", map[string]any{"mode": "reply", "replyToMailId": "m-normal", "body": "本地草稿测试"}); failed || !strings.Contains(text, draft.DraftID) {
			t.Fatal("重复建稿", text)
		}
		receipt("draft")
		if text, failed = callMcpTool(t, url, key, "send_draft", map[string]any{"draftId": draft.DraftID}); failed {
			t.Fatal(text)
		}
		pending := receipt(ApprovalPending)
		if text, failed = callMcpTool(t, url, key, "send_draft", map[string]any{"draftId": draft.DraftID}); failed || !strings.Contains(text, pending.ApprovalID) {
			t.Fatal("重复审批", text)
		}
		receipt(ApprovalPending)
		if text, failed = callMcpTool(t, url, key, "update_draft", map[string]any{"draftId": draft.DraftID, "body": "用户修改后的内容"}); failed {
			t.Fatal(text)
		}
		if _, err = mgr.ApproveSendRequest(sess, pending.ApprovalID); err == nil {
			t.Fatal("旧审批仍可入队")
		}
		receipt(ApprovalRejected)
		if _, err = sess.DB.Exec(`DELETE FROM automation_receipts WHERE approval<>'' AND run_id=?`, job.ID); err != nil {
			t.Fatal(err)
		}
		if text, failed = callMcpTool(t, url, key, "send_draft", map[string]any{"draftId": draft.DraftID}); failed {
			t.Fatal(text)
		}
		pending = receipt(ApprovalPending)
		if err = automation.Finish(t.Context(), sess.DB, job.ID, "completed", nil); err != nil {
			t.Fatal(err)
		}
		replay := func() error {
			return automation.Manage(t.Context(), sess.DB, task.ID, task.Revision, "retry", job.ID, time.Now())
		}
		if err = replay(); err == nil || !strings.Contains(err.Error(), "发件审批") {
			t.Fatal("审批期间允许重跑", err)
		}
		if _, err = sess.DB.Exec(`UPDATE mcp_send_approvals SET expires_at=0 WHERE id=?`, pending.ApprovalID); err != nil {
			t.Fatal(err)
		}
		receipt(ApprovalExpired)
		if _, err = sess.DB.Exec(`UPDATE mcp_send_approvals SET expires_at=? WHERE id=?`, time.Now().Add(time.Minute).UnixMilli(), pending.ApprovalID); err != nil {
			t.Fatal(err)
		}
		if err = mgr.RejectSendRequest(sess, pending.ApprovalID); err != nil {
			t.Fatal(err)
		}
		receipt(ApprovalRejected)
		if err = replay(); err != nil {
			t.Fatal("拒绝后可再次执行", err)
		}
	}
}
