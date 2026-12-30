package services

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"omnimail/internal/omniagent"
)

func (f *omniFixture) checkCount(query string, want int) {
	f.t.Helper()
	var got int
	if err := f.sess.DB.QueryRow(query).Scan(&got); err != nil || got != want {
		f.t.Fatalf("%s: got %d, want %d (%v)", query, got, want, err)
	}
}

func TestOmniApprovalModes(t *testing.T) {
	for _, mode := range []string{"manual", "auto"} {
		t.Run(mode, func(t *testing.T) {
			var f *omniFixture
			f = newOmniFixture(t, mode == "auto", func(n int, input string) string {
				if n == 1 {
					label := map[string]string{"manual": "手动确认", "auto": "全自动"}[mode]
					if !strings.Contains(input, "本次执行模式为"+label) {
						t.Error("模型未收到实际执行模式")
					}
					var payload struct {
						Tools []struct{ Function struct{ Name string } }
					}
					if err := json.Unmarshal([]byte(input), &payload); err != nil {
						t.Error(err)
					}
					names := map[string]bool{}
					for _, tool := range payload.Tools {
						name := tool.Function.Name
						if names[name] || name == "run_automation" {
							t.Errorf("意外或重复工具 %q", name)
						}
						names[name] = true
					}
					for _, tool := range f.svc.mcpMgr.AgentTools() {
						if !names[tool.Name] {
							t.Errorf("missing %s", tool.Name)
						}
					}
					if !names["read_thread"] || !names["search_mailbox"] {
						t.Error("缺少工作空间检索与往来工具")
					}
					return toolReply(toolRequest{"update_messages", `{"mailIds":["one"],"starred":true}`},
						toolRequest{"upsert_calendar_event", `{"title":"合成预约","accountId":"a","startTime":"2027-01-12T16:00:00+08:00","endTime":"2027-01-12T16:30:00+08:00"}`})
				}
				return textReply("已创建日程。")
			})
			req := f.request("one")
			req.ApprovalMode = mode
			req.Prompt = "标星当前邮件并创建测试日程"
			out := f.send(req)
			if mode == "manual" {
				turn := f.wait(out, "waiting_permission")
				if approval := turn.Progress.Omni.Waiting; approval.Kind != "update_messages" || !strings.Contains(approval.Detail, "标星") || !strings.Contains(approval.Detail, "HiddenSubject") {
					t.Fatal(turn)
				}
				f.checkCount("SELECT is_starred FROM messages WHERE id='one'", 0)
				f.decide(turn, "allow", "")
				turn = f.wait(out, "waiting_permission")
				if approval := turn.Progress.Omni.Waiting; approval.Kind != "upsert_calendar_event" || !strings.Contains(approval.Detail, "开始时间") || !strings.Contains(approval.Detail, "合成预约") {
					t.Fatal(turn)
				}
				f.checkCount("SELECT COUNT(*) FROM calendar_events WHERE title='合成预约'", 0)
				f.decide(turn, "allow", "")
			}
			turn := f.wait(out, "completed")
			p := turn.Progress.Omni
			if p.ApprovalMode != mode || p.Tools != 2 || p.Calls != 2 || p.Partial || !strings.Contains(turn.Content, "已保存日程") {
				t.Fatal(p, turn.Content)
			}
			f.checkCount("SELECT is_starred FROM messages WHERE id='one'", 1)
			f.checkCount("SELECT COUNT(*) FROM calendar_events WHERE title='合成预约'", 1)
			f.checkCount("SELECT COUNT(*) FROM omni_runs WHERE memory<>''", 0)
		})
	}
}

func TestOmniApprovalChoiceBoundToSubmission(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string { return textReply("答复") })
	ctx := context.Background()
	req := f.request()
	req.SubmissionID = "submission-modes"
	out := f.send(req)
	if f.wait(out, "completed").Progress.Omni.ApprovalMode != "manual" {
		t.Fatal("默认模式发生变化")
	}
	if f.send(req).AssistantTurn.ID != out.AssistantTurn.ID {
		t.Fatal("重复提交")
	}
	req.ApprovalMode = "auto"
	if _, err := f.svc.SendTurn(ctx, req); err != omniagent.ErrStale {
		t.Fatal(err)
	}
	req.SubmissionID = "other"
	for _, mode := range []string{"auto ", "AUTO", "automatic"} {
		req.ApprovalMode = mode
		if _, err := f.svc.SendTurn(ctx, req); err == nil {
			t.Fatal("接受无效模式", mode)
		}
	}
	req.ApprovalMode = "auto"
	req.WorkspaceContext = nil
	if _, err := f.svc.SendTurn(ctx, req); err == nil {
		t.Fatal("缺少工作空间")
	}
	req.Engine = "codex"
	if _, err := f.svc.SendTurn(ctx, req); err == nil {
		t.Fatal("其他引擎接受模式")
	}
	if f.calls.Load() != 1 {
		t.Fatal(f.calls.Load())
	}
}

func TestOmniAutomaticStillAsksForInput(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"request_input", `{"question":"请提供日期"}`})
		}
		if !strings.Contains(input, "下周一") {
			t.Error("缺少用户回答")
		}
		return textReply("收到日期")
	})
	req := f.request()
	req.ApprovalMode = "auto"
	out := f.send(req)
	turn := f.wait(out, "waiting_input")
	if turn.Progress.Omni.ApprovalMode != "auto" {
		t.Fatal(turn)
	}
	f.decide(turn, "answer", "下周一")
	if f.wait(out, "completed").Progress.Omni.Calls != 2 {
		t.Fatal(f.calls.Load())
	}
}

func TestOmniManualDenyAndInvalidOperations(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"create_draft", `{"to":["x"],"approvalMode":"auto"}`}, toolRequest{"update_messages", `{"mailIds":["one"],"starred":true,"starred":false}`}, toolRequest{"create_draft", `{"body":"abc"}`})
		}
		return textReply("已跳过。")
	})
	out := f.send(f.request())
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Tools != 2 || turn.Progress.Omni.Waiting.Kind != "create_draft" {
		t.Fatal(turn)
	}
	f.decide(turn, "deny", "")
	p := f.wait(out, "completed").Progress.Omni
	for i, tr := range p.Trace {
		want := "invalid"
		if i == 2 {
			want = "denied"
		}
		if tr.Status != want {
			t.Fatal(tr)
		}
	}
	f.checkCount("SELECT COUNT(*) FROM drafts", 0)
}
