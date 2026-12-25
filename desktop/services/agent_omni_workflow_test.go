package services

import (
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/mcpserver"
	"omnimail/internal/omniagent"
	"omnimail/internal/outbox"
)

func TestOmniWorkspaceEditSelectedDraftThenSend(t *testing.T) {
	for _, mode := range []string{"manual", "auto"} {
		t.Run(mode, func(t *testing.T) {
			var id string
			f := newOmniFixture(t, false, func(n int, input string) string {
				switch n {
				case 1:
					return toolReply(readFirst)
				case 2:
					if !strings.Contains(input, "修改前的内容") {
						t.Error("缺少草稿原文")
					}
					return toolReply(toolRequest{"update_draft", fmt.Sprintf(`{"draftId":%q,"body":"改后的内容"}`, id)})
				case 3:
					if strings.Contains(input, "修改前的内容") {
						t.Error("再次向模型发送过期草稿内容")
					}
					return toolReply(toolRequest{"send_draft", fmt.Sprintf(`{"draftId":%q}`, id)})
				}
				return textReply("邮件已发送。")
			})
			d, err := outbox.SaveDraft(f.sess.DB, outbox.ComposeDraftState{Mode: "new", AccountID: "a", Subject: "合成测试", To: []string{"demo@example.test"}, Body: "修改前的内容"})
			if err != nil {
				t.Fatal(err)
			}
			id = d.ID
			req := f.request()
			req.ApprovalMode = mode
			req.WorkspaceContext.References = []mcpserver.WorkspaceReference{{Kind: "draft", ID: id}}
			out := f.send(req)
			if mode == "manual" {
				for _, kind := range []string{"read_selected_mail", "update_draft", "send_draft"} {
					turn := f.wait(out, "waiting_permission")
					if turn.Progress.Omni.Waiting.Kind != kind {
						t.Fatal(turn)
					}
					f.decide(turn, "allow", "")
				}
			}
			turn := f.wait(out, "completed")
			if turn.Progress.Omni.Partial || !strings.Contains(turn.Content, "已加入发件箱") {
				t.Fatal(turn.Content, turn.ToolTraces)
			}
			f.checkCount("SELECT COUNT(*) FROM outbox_jobs WHERE state='undo_pending'", 1)
		})
	}
}

func TestOmniExpireAfterWrite(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		return toolReply(toolRequest{"create_draft", `{"body":"合成内容"}`}, toolRequest{"update_messages", `{"mailIds":["one"],"starred":true}`})
	})
	out := f.send(f.request())
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	turn := f.wait(out, "waiting_permission")
	if _, err := f.sess.DB.Exec(`UPDATE omni_runs SET checkpoint=json_set(checkpoint,'$.Progress.waiting.expiresAt',0) WHERE id=?`, turn.ID); err != nil {
		t.Fatal(err)
	}
	f.svc.omni(f.sess).Expire(t.Context())
	final := f.wait(out, "cancelled")
	if !strings.Contains(final.Content, "确认已过期") || !strings.Contains(final.Content, "已保存草稿") {
		t.Fatal("自动过期遗漏了已完成的操作", final.Content)
	}
	f.checkCount("SELECT COUNT(*) FROM drafts", 1)
	f.checkCount("SELECT is_starred FROM messages WHERE id='one'", 0)
}

func TestOmniWorkspaceDuplicateMutationAndRestart(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			c := toolRequest{"create_draft", `{"mode":"new","body":"样本"}`}
			return toolReply(c, c)
		}
		return textReply("已保存。")
	})
	req := f.request()
	req.ApprovalMode = "auto"
	req.SubmissionID = "repeat"
	out := f.send(req)
	final := f.wait(out, "completed")
	if len(final.ToolTraces) != 2 || final.ToolTraces[1].Status != "denied" {
		t.Fatal(final)
	}
	if f.send(req).AssistantTurn.ID != final.ID {
		t.Fatal("提交编号未能去重")
	}
	f.checkCount("SELECT COUNT(*) FROM drafts", 1)
	rt := f.svc.omni(f.sess)
	submitted, err := rt.Begin(t.Context(), omniagent.Request{Prompt: "恢复", Session: agentharness.AgentSessionDTO{Title: "恢复"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.sess.DB.Exec(`UPDATE omni_runs SET checkpoint=json_set(checkpoint,'$.PendingWrite','create_draft') WHERE id=?`, submitted.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	omniagent.Recover(f.sess.DB)
	other := SendAgentTurnResponse{Session: submitted.Session, AssistantTurn: submitted.Assistant}
	f.decide(f.wait(other, "interrupted"), "resume", "")
	turn := f.wait(other, "completed")
	if !turn.Progress.Omni.Partial || !strings.Contains(turn.Content, "核实") || f.calls.Load() != 2 {
		t.Fatal(turn)
	}
	f.checkCount("SELECT COUNT(*) FROM drafts", 1)
}

func TestOmniWorkspaceChangesSelectedCalendar(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"upsert_calendar_event", `{"accountId":"a","uid":"event1","title":"调整时间","startTime":"2027-01-12T16:00:00+08:00","endTime":"2027-01-12T16:30:00+08:00"}`},
				toolRequest{"update_messages", `{"mailIds":["one"],"starred":true}`})
		}
		return textReply("已创建日程。")
	})
	req := f.request()
	req.ApprovalMode = "auto"
	req.WorkspaceContext.References = []mcpserver.WorkspaceReference{{Kind: "calendar", ID: "event1", AccountID: "a"}}
	turn := f.wait(f.send(req), "completed")
	if !strings.Contains(turn.Content, "已保存日程") || !turn.Progress.Omni.Partial || f.calls.Load() != 1 {
		t.Fatal(turn.Content)
	}
	f.checkCount("SELECT is_starred FROM messages WHERE id='one'", 0)
	f.checkCount("SELECT COUNT(*) FROM calendar_events WHERE uid='event1' AND title='调整时间'", 1)
}

func TestOmniWorkspaceDraftPrefillFailure(t *testing.T) {
	for _, name := range []string{"create_draft", "ui_open_compose_prefill"} {
		t.Run(name, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, _ string) string {
				if n == 1 {
					return toolReply(toolRequest{name, `{"mode":"new","accountId":"a","to":["[地址1]"],"bcc":["[地址2]"],"body":"测试正文"}`})
				}
				return textReply("已保存草稿。")
			})
			if _, err := f.sess.DB.Exec(`CREATE TRIGGER reject_bcc BEFORE INSERT ON drafts WHEN json_array_length(new.bcc_json)>0 BEGIN SELECT RAISE(ABORT,'reject bcc'); END`); err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.ApprovalMode = "auto"
			req.Prompt = "创建草稿，收件人 first@example.test，密送 second@example.test"
			turn := f.wait(f.send(req), "completed")
			if !turn.Progress.Omni.Partial || strings.Contains(turn.Content, "已保存草稿") {
				t.Fatal(turn.Content)
			}
			f.checkCount("SELECT COUNT(*) FROM drafts", 0)
			f.checkCount("SELECT COUNT(*) FROM messages WHERE folder='drafts'", 0)
		})
	}
}
