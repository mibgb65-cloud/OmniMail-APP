package services

import (
	"encoding/json"
	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
	"strings"
	"testing"
	"time"
)

func TestAutomationPinnedOmniAndFollowUp(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, body string) string {
		if !strings.Contains(body, "task-model") {
			t.Error("没有使用授权模型")
		}
		switch n {
		case 1:
			if strings.Contains(body, `"name":"create_draft"`) || strings.Contains(body, `"name":"configure_automation"`) || !strings.Contains(body, `"name":"list_accounts"`) {
				t.Error("只读工具范围不符")
			}
			return toolReply(toolRequest{"list_accounts", `{}`})
		case 2:
			return textReply("原任务统计结果。")
		default:
			if !strings.Contains(body, "原任务统计结果") {
				t.Error("追问没有原运行结果")
			}
			return textReply("进一步说明。")
		}
	})
	task, err := f.svc.SaveAutomation("personal", automation.Task{Name: "每日分析", Engine: "omni", Options: &automation.Options{Model: "task-model", Access: "read"}, Prompt: "查看账户数量", Enabled: true, Cadence: "daily", LocalTime: "12:20"})
	if err != nil || task.Options.Provider != "custom" {
		t.Fatal(task, err)
	}
	s := config.LoadProfileSettings(f.sess.ProfileDir)
	s.AiModel = "another-model"
	s.OmniRevision++
	if err = config.SaveProfileSettings(f.sess.ProfileDir, s); err != nil {
		t.Fatal(err)
	}
	if err = f.svc.ManageAutomation("personal", task.ID, task.Revision, "run", 0); err != nil {
		t.Fatal(err)
	}
	run := awaitRun(t, f.svc, "completed")
	if run.Model != "task-model" || run.Provider != "custom" || run.Engine != "omni" || f.calls.Load() != 2 {
		t.Fatal(run, f.calls.Load())
	}
	req := f.request()
	req.SessionID, req.Prompt, req.Model = run.SessionID, "详细解释这次的结果", s.AiModel
	out := f.send(req)
	if out.Session.AutomationID != task.ID {
		t.Fatal(out.Session)
	}
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "model" {
		t.Fatal("追问意外沿用后台授权")
	}
	f.decide(turn, "allow", "")
	f.wait(out, "completed")
	state, err := omniagent.Load(f.sess.DB, turn.ID)
	if err != nil || state.Background || state.Access != "" || state.Binding == nil || state.Binding.Model != "task-model" {
		t.Fatal(err)
	}
	runs, err := f.svc.AutomationHistory("personal", task.ID, 0)
	if err != nil || len(runs) != 1 || runs[0].TurnID != run.TurnID {
		t.Fatal(runs, err)
	}
}

func TestAutomationCommandAfterCapabilityLookup(t *testing.T) {
	var task automation.Task
	f := newOmniFixture(t, false, func(n int, body string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"read_automations", `{"section":"capabilities"}`})
		case 2:
			if !strings.Contains(body, "omniProviders") {
				t.Error("未收到可用服务商")
			}
			query, _ := json.Marshal(automation.Inquiry{Section: "task", TaskID: task.ID})
			return toolReply(toolRequest{"read_automations", string(query)})
		case 3:
			raw, _ := json.Marshal(automation.Change{TaskID: task.ID, Revision: task.Revision, Changes: `{"operation":"pause"}`})
			return toolReply(toolRequest{"configure_automation", string(raw)})
		}
		return textReply("请确认暂停任务。")
	})
	var err error
	task, err = f.svc.SaveAutomation("personal", automation.Task{Name: "日报", Prompt: "整理", Cadence: "daily", LocalTime: "12:00", Engine: "omni", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt, req.ApprovalMode = "查看可用的 AI 并暂停日报", "auto"
	turn := f.wait(f.send(req), "completed")
	p, err := f.svc.OmniProposalAction(t.Context(), "personal", turn.ID, "P1", true)
	if err != nil {
		t.Fatal(err)
	}
	state, err := f.svc.ListAutomations("personal")
	if err != nil || len(state.Tasks) != 2 || state.Tasks[0].OriginTurn != turn.ID || state.Tasks[0].ID != p.Saved || !state.Tasks[1].Enabled {
		t.Fatal(state, err)
	}
	if err = f.svc.ManageAutomation("personal", p.Saved, 1, "approve", 0); err != nil {
		t.Fatal(err)
	}
	state, err = f.svc.ListAutomations("personal")
	if err != nil || len(state.Tasks) != 1 || state.Tasks[0].Enabled {
		t.Fatal(state, err)
	}
}

func TestAutomationCLIModelAndEffort(t *testing.T) {
	svc, _, driver := testAutomations(t)
	task, err := svc.SaveAutomation("personal", automation.Task{Engine: "codex", Name: "自动汇总", Prompt: "执行汇总", Cadence: "daily", LocalTime: "10:20", Options: &automation.Options{Model: "task-model", Effort: "high", Access: "write"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.ManageAutomation("personal", task.ID, task.Revision, "trial", 0); err != nil {
		t.Fatal(err)
	}
	select {
	case req := <-driver.started:
		close(driver.release)
		if req.Model != "task-model" || req.Effort != "high" || req.AdvancedPermissions {
			t.Fatal("试运行模型、强度或权限不符")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("任务未开始")
	}
	run := awaitRun(t, svc, "completed")
	if run.Model != "task-model" || run.Effort != "high" || !run.Trial {
		t.Fatal(run)
	}
}
