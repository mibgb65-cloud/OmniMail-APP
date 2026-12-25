package services

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mcpserver"
	"omnimail/internal/omniagent"
	"omnimail/internal/outbox"
)

func TestOmniWorkspaceSendBlocked(t *testing.T) {
	for _, tc := range []struct{ name, reason string }{{"attachment", "写信窗口"}, {"receive-only", "仅能收件"}, {"empty", "收件人"}, {"scheduled", "定时"}, {"html", "写信窗口"}} {
		t.Run(tc.name, func(t *testing.T) {
			var id string
			f := newOmniFixture(t, true, func(n int, input string) string {
				if n == 1 {
					return toolReply(toolRequest{"send_draft", fmt.Sprintf(`{"draftId":%q}`, id)})
				}
				return textReply("我发好了。")
			})
			d := outbox.ComposeDraftState{Mode: "new", AccountID: "a", Subject: "测试发送", Body: "合成正文", To: []string{"test@example.test"}}
			switch tc.name {
			case "attachment":
				d.Attachments = []outbox.DraftAttachmentDTO{{ID: "file", Name: "sample.txt", Status: "ready"}}
			case "receive-only":
				if _, err := f.sess.DB.Exec(`UPDATE accounts SET send_mode='receive-only' WHERE id='a'`); err != nil {
					t.Fatal(err)
				}
			case "empty":
				d.To = nil
			case "html":
				d.BodyHTML = "<p>不同于所见的正文</p>"
			case "scheduled":
				d.ScheduledAtUnixMs = time.Now().Add(time.Hour).UnixMilli()
			}
			saved, err := outbox.SaveDraft(f.sess.DB, d)
			if err != nil {
				t.Fatal(err)
			}
			id = saved.ID
			req := f.request()
			req.ApprovalMode = "auto"
			turn := f.wait(f.send(req), "completed")
			if !turn.Progress.Omni.Partial || !strings.Contains(turn.Content, "未加入发件箱") || !strings.Contains(turn.Content, tc.reason) || strings.Contains(turn.Content, "发好了") {
				t.Fatal(turn.Content, turn.ToolTraces)
			}
			f.checkCount("SELECT COUNT(*) FROM outbox_jobs", 0)
			f.checkCount("SELECT COUNT(*) FROM drafts", 1)
		})
	}
}

func TestOmniWorkspaceConcurrentSendLimit(t *testing.T) {
	f := newOmniFixture(t, true, func(int, string) string { t.Error("业务操作调用了模型"); return "" })
	prepare := func() omniagent.WorkspaceOperation {
		d, err := outbox.SaveDraft(f.sess.DB, outbox.ComposeDraftState{Mode: "new", AccountID: "a", To: []string{"recipient@example.test"}, Subject: "审计隐私测试", Body: "合成正文"})
		if err != nil {
			t.Fatal(err)
		}
		args := fmt.Sprintf(`{"draftId":%q}`, d.ID)
		op, err := f.svc.mcpMgr.PrepareOmniTool(t.Context(), f.sess, omniagent.WorkspaceCall{Name: "send_draft", Args: []byte(args)})
		if err != nil {
			t.Fatal(err)
		}
		return op
	}
	for range 9 {
		if _, err := prepare().Execute(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	f.checkCount("SELECT COUNT(*) FROM mcp_audit_logs WHERE tool_name='send_draft' AND status='allowed'", 9)
	if err := mcpserver.ClearAuditLogs(f.sess.DB); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		op := prepare()
		go func() {
			<-start
			_, err := op.Execute(t.Context())
			results <- err
		}()
	}
	close(start)
	var limited int
	for range 2 {
		if err := <-results; err != nil {
			if apperr.CodeOf(err) != apperr.CodeMcpRateLimited {
				t.Error(err)
			}
			limited++
		}
	}
	if limited != 1 {
		t.Fatalf("受限请求数 %d", limited)
	}
	f.checkCount("SELECT COUNT(*) FROM outbox_jobs WHERE state='undo_pending'", 10)
	f.checkCount("SELECT COUNT(*) FROM mcp_audit_logs WHERE tool_name='send_draft' AND status='allowed'", 1)
	f.checkCount("SELECT COUNT(*) FROM mcp_audit_logs WHERE target_summary LIKE '%@%' OR target_summary LIKE '%审计隐私测试%'", 0)
	// 滚动一小时后恢复配额。已写入的发件任务应继续保留。
	if _, err := f.sess.DB.Exec(`UPDATE outbox_jobs SET created_at=created_at-3600001`); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare().Execute(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.checkCount("SELECT COUNT(*) FROM outbox_jobs", 11)
}

func TestOmniWorkspaceRevokedAfterWrite(t *testing.T) {
	var f *omniFixture
	f = newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"create_draft", `{"body":"合成的草稿"}`})
		}
		if _, err := f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='one'`); err != nil {
			t.Error(err)
		}
		return toolReply(toolRequest{"update_messages", `{"mailIds":["two"],"starred":true}`})
	})
	req := f.request("one")
	req.ApprovalMode = "auto"
	turn := f.wait(f.send(req), "failed")
	if !strings.Contains(turn.Content, "已保存草稿") || f.calls.Load() != 2 {
		t.Fatal(turn.Content)
	}
	f.checkCount("SELECT COUNT(*) FROM drafts", 1)
	f.checkCount("SELECT is_starred FROM messages WHERE id='two'", 0)
}
