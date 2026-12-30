package services

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/ai/modelinfo"
	"omnimail/internal/omniagent"
)

func TestOmniTimeoutContinue(t *testing.T) {
	for _, mode := range []string{"button", "message"} {
		t.Run(mode, func(t *testing.T) {
			f := newOmniFixture(t, true, func(n int, in string) string {
				if n == 0 {
					return `{"data":[{"id":"fixture","reasoning_levels":["low","high"]}]}`
				}
				if !strings.Contains(in, `"reasoning_effort":"high"`) {
					t.Error("模型请求未沿用任务开始时选择的思考强度")
				}
				if n == 1 {
					return toolReply(toolRequest{"search_messages", `{"query":"客户项目"}`})
				}
				if n != 2 || !strings.Contains(in, "查找客户项目") || !strings.Contains(in, "客户项目甲") || !strings.Contains(in, "M1 · mail id=one") {
					t.Error("未沿用原问题、选中项和已核对的检索结果")
				}
				return textReply("查到 [S1]。")
			})
			if _, err := f.sess.DB.Exec(`UPDATE messages SET body_text='客户项目甲', received_at=? WHERE id='two'`, time.Now().UnixMilli()-1000); err != nil {
				t.Fatal(err)
			}
			req := f.request("one")
			if _, err := f.svc.GetOmniModelOptions(t.Context(), f.sess.Meta.ID); err != nil {
				t.Fatal(err)
			}
			req.Prompt = "查找客户项目"
			req.Effort = "high"
			out := f.send(req)
			f.decide(f.wait(out, "waiting_permission"), "allow", "")
			f.decide(f.wait(out, "waiting_permission"), "allow", "")
			turn := f.wait(out, "waiting_permission")
			rt := f.svc.omni(f.sess)
			run, err := rt.Resume(t.Context(), turn.ID, turn.Progress.Omni.Seq, "allow", "")
			if err != nil {
				t.Fatal(err)
			}
			run.Elapsed = omniagent.MaxActive
			if err = rt.Execute(t.Context(), run); err != nil {
				t.Fatal(err)
			}
			paused := f.wait(out, "interrupted")
			if p := paused.Progress.Omni; p.PausedBy != "timeout" || p.StartedAt != 0 || p.ActiveTool != "" || p.Effort != "high" {
				t.Fatal("未标出超时原因")
			}
			// 模拟重开工作空间后尚未完成模型发现，续接应直接使用检查点。
			f.sess.ModelCatalog = &modelinfo.Cache{}
			req = f.request("two")
			req.Effort = "low"
			req.Prompt, req.SessionID, req.SubmissionID = "继续", out.Session.ID, "resume-test"
			if mode == "message" {
				if res := f.send(req); res.AssistantTurn.ID != paused.ID || res.UserTurn.ID != out.UserTurn.ID {
					t.Fatal("误建新任务")
				}
			} else {
				f.decide(paused, "resume", "")
			}
			pending := f.wait(out, "waiting_permission")
			if pending.Progress.Omni.Waiting.Kind != "model" || pending.Progress.Omni.Tools != 1 {
				t.Fatal("已完成的查询被重放")
			}
			f.decide(pending, "allow", "")
			final := f.wait(out, "completed")
			if mode == "message" && f.send(req).AssistantTurn.ID != final.ID {
				t.Fatal("重复提交创建了新任务")
			}
			if f.calls.Load() != 2 || final.Content != "查到 [S1]。" || f.count("omni_runs") != 1 {
				t.Fatal("任务续接失败")
			}
		})
	}
}

func TestOmniTimeoutAfterWrite(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"create_draft", `{"body":"合成内容"}`},
				toolRequest{"update_messages", `{"mailIds":["one"],"starred":true}`})
		}
		return textReply("已完成。")
	})
	out := f.send(f.request())
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	wait := f.wait(out, "waiting_permission")
	rt := f.svc.omni(f.sess)
	run, err := rt.Resume(t.Context(), wait.ID, wait.Progress.Omni.Seq, "allow", "")
	if err != nil {
		t.Fatal(err)
	}
	run.Elapsed = omniagent.MaxActive
	if err = rt.Execute(t.Context(), run); err != nil {
		t.Fatal(err)
	}
	paused := f.wait(out, "interrupted")
	if !strings.Contains(paused.Content, "已保存草稿") {
		t.Fatal("超时丢失写入回执")
	}
	f.decide(paused, "resume", "")
	next := f.wait(out, "waiting_permission")
	if next.Progress.Omni.Waiting.Kind != "update_messages" || f.calls.Load() != 1 {
		t.Fatal("未从同一批次下一个待审批步骤继续")
	}
	f.decide(next, "allow", "")
	f.wait(out, "completed")
	f.checkCount("SELECT COUNT(*) FROM drafts", 1)
	f.checkCount("SELECT is_starred FROM messages WHERE id='one'", 1)
}
