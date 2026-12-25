package services

import (
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/outbox"
)

func TestOmniWorkspaceSendAndUndo(t *testing.T) {
	for _, mode := range []string{"manual", "auto"} {
		t.Run(mode, func(t *testing.T) {
			var f *omniFixture
			var draftID string
			f = newOmniFixture(t, mode == "auto", func(n int, input string) string {
				if strings.Contains(input, "sample@example.test") {
					t.Error("原始地址进入模型上下文")
				}
				switch n {
				case 1:
					if !strings.Contains(input, "[地址1]") {
						t.Error("缺少本次收件地址代号")
					}
					return toolReply(toolRequest{"create_draft", `{"mode":"new","accountId":"a","to":["[地址1]"],"subject":"合成主题","body":"初稿"}`})
				case 2:
					err := f.sess.DB.QueryRow("SELECT id FROM drafts WHERE subject='合成主题'").Scan(&draftID)
					if err != nil || !strings.Contains(input, draftID) {
						t.Error("缺少草稿回执", err)
					}
					return toolReply(toolRequest{"update_draft", fmt.Sprintf(`{"draftId":%q,"body":"确认过的正文"}`, draftID)})
				case 3:
					return toolReply(toolRequest{"send_draft", fmt.Sprintf(`{"draftId":%q}`, draftID)})
				}
				return textReply("邮件已发送。")
			})
			req := f.request()
			req.ApprovalMode = mode
			req.Prompt = "创建草稿，修改后发给 sample@example.test"
			out := f.send(req)
			if mode == "manual" {
				for _, kind := range []string{"create_draft", "update_draft", "send_draft"} {
					turn := f.wait(out, "waiting_permission")
					wait := turn.Progress.Omni.Waiting
					if wait.Kind != kind {
						t.Fatal(wait)
					}
					if kind == "send_draft" {
						for _, detail := range []string{"sample@example.test", "team@example.test", "合成主题", "确认过的正文"} {
							if !strings.Contains(wait.Detail, detail) {
								t.Error("确认卡缺少", detail)
							}
						}
					}
					f.checkCount("SELECT COUNT(*) FROM outbox_jobs", 0)
					f.decide(turn, "allow", "")
				}
			}
			final := f.wait(out, "completed")
			if !strings.Contains(final.Content, "已加入发件箱") || strings.Contains(final.Content, "已发送") || final.Progress.Omni.Calls != 4 {
				t.Fatal(final.Content, final.ToolTraces)
			}
			f.checkCount("SELECT COUNT(*) FROM outbox_jobs WHERE state='undo_pending' AND not_before_at-created_at>=10000", 1)
			f.checkCount("SELECT COUNT(*) FROM mcp_send_approvals", 0)
			var job string
			if err := f.sess.DB.QueryRow("SELECT id FROM outbox_jobs WHERE draft_id=?", draftID).Scan(&job); err != nil {
				t.Fatal(err)
			}
			restored, err := outbox.NewScheduler(nil, nil).UndoSend(f.sess, job)
			if err != nil || len(restored.To) != 1 || restored.To[0] != "sample@example.test" || restored.Body != "确认过的正文" {
				t.Fatal(err, restored)
			}
		})
	}
}

func TestOmniSendChangesRequireNewApproval(t *testing.T) {
	var id string
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"send_draft", fmt.Sprintf(`{"draftId":%q}`, id)})
		}
		return textReply("已跳过。")
	})
	d, err := outbox.SaveDraft(f.sess.DB, outbox.ComposeDraftState{Mode: "new", AccountID: "a", To: []string{"original@example.test"}, Body: "原版"})
	if err != nil {
		t.Fatal(err)
	}
	id = d.ID
	out := f.send(f.request())
	turn := f.wait(out, "waiting_permission")
	d.Body = "新版本"
	d.To = []string{"new@example.test"}
	if _, err = outbox.SaveDraft(f.sess.DB, d); err != nil {
		t.Fatal(err)
	}
	f.decide(turn, "allow", "")
	turn = f.wait(out, "waiting_permission")
	if !strings.Contains(turn.Progress.Omni.Waiting.Detail, "新版本") {
		t.Fatal(turn)
	}
	f.decide(turn, "deny", "")
	f.wait(out, "completed")
	f.checkCount("SELECT COUNT(*) FROM outbox_jobs", 0)
}
