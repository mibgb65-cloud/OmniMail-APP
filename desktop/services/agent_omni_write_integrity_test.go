package services

import (
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/omniagent"
	"omnimail/internal/outbox"
)

func TestOmniSendRequiresCurrentDraft(t *testing.T) {
	for _, tc := range []string{"edit-failed", "failed-recipient", "changed-after-read", "changed-same-batch", "revoked-in-queue", "pending-approval"} {
		t.Run(tc, func(t *testing.T) {
			var f *omniFixture
			var id string
			f = newOmniFixture(t, false, func(n int, _ string) string {
				send := toolRequest{"send_draft", fmt.Sprintf(`{"draftId":%q}`, id)}
				switch tc {
				case "edit-failed":
					if n == 1 {
						return toolReply(toolRequest{"update_draft", fmt.Sprintf(`{"draftId":%q,"accountId":"missing","body":"新正文"}`, id)}, send)
					}
				case "failed-recipient":
					if n == 1 {
						subject := toolRequest{"update_draft", fmt.Sprintf(`{"draftId":%q,"subject":"修改主题"}`, id)}
						invalid := toolRequest{"update_draft", fmt.Sprintf(`{"draftId":%q,"to":"[地址1]"}`, id)}
						return toolReply(subject, invalid, send)
					}
				case "changed-after-read", "changed-same-batch":
					if n == 1 {
						return toolReply(toolRequest{"get_draft", send.args})
					}
					if n == 2 {
						if _, err := f.sess.DB.Exec(`UPDATE drafts SET body_text='另一版' WHERE id=?`, id); err != nil {
							t.Error(err)
						}
						if tc == "changed-same-batch" {
							return toolReply(toolRequest{"get_draft", send.args}, send)
						}
						return toolReply(send)
					}
				case "revoked-in-queue":
					if n == 1 {
						return toolReply(send)
					}
				case "pending-approval":
					if n == 1 {
						return toolReply(readFirst, previewFirst)
					}
					if n == 3 {
						return toolReply(send)
					}
				}
				return textReply("已发送。")
			})
			req := f.request("one")
			req.ApprovalMode = "auto"
			if tc == "pending-approval" {
				preview := f.wait(f.send(req), "completed")
				id = f.act(preview, "save").DraftID
				if f.act(preview, "send").ApprovalID == "" {
					t.Fatal("未创建审批")
				}
			} else {
				d, err := outbox.SaveDraft(f.sess.DB, outbox.ComposeDraftState{AccountID: "a", To: []string{"old@example.test"}, Body: "旧正文"})
				if err != nil {
					t.Fatal(err)
				}
				id = d.ID
			}
			if tc == "revoked-in-queue" {
				_, err := f.sess.DB.Exec(`CREATE TRIGGER revoke_in_queue AFTER INSERT ON outbox_jobs BEGIN UPDATE messages SET ai_blocked=1 WHERE id='one'; END`)
				if err != nil {
					t.Fatal(err)
				}
			}
			turn := f.wait(f.send(req), "completed")
			if !turn.Progress.Omni.Partial || strings.Contains(turn.Content, "已发送") {
				t.Fatal(turn.Content)
			}
			f.checkCount("SELECT count(*) FROM outbox_jobs", 0)
			f.checkCount("SELECT count(*) FROM messages WHERE folder='outbox'", 0)
		})
	}
}

func TestOmniDenialSurvivesRestart(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"create_draft", `{"body":"跳过"}`}, toolRequest{"update_messages", `{"mailIds":["two"],"starred":true}`})
		}
		return textReply("已完成")
	})
	out := f.send(f.request())
	first := f.wait(out, "waiting_permission")
	if _, err := f.svc.omni(f.sess).Resume(t.Context(), first.ID, first.Progress.Omni.Seq, "deny", ""); err != nil {
		t.Fatal(err)
	}
	omniagent.Recover(f.sess.DB)
	f.decide(f.wait(out, "interrupted"), "resume", "")
	next := f.wait(out, "waiting_permission")
	if next.Progress.Omni.Waiting.Kind != "update_messages" {
		t.Fatal(next.Progress.Omni.Waiting)
	}
	f.decide(next, "allow", "")
	f.wait(out, "completed")
	f.checkCount("SELECT count(*) FROM drafts", 0)
	f.checkCount("SELECT is_starred FROM messages WHERE id='two'", 1)
}
