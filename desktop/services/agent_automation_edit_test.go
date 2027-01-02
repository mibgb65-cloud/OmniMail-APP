package services

import (
	"encoding/json"
	"strings"
	"testing"

	"omnimail/internal/automation"
)

func TestOmniAutomationFromConversation(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			if !strings.Contains(in, "configure_automation") || !strings.Contains(in, "read_automations") {
				t.Error("普通会话未发现自动化工具")
			}
			return toolReply(toolRequest{"read_automations", `{"section":"schema"}`})
		}
		if n == 2 {
			if !strings.Contains(in, "rule_hit=") || !strings.Contains(in, "await_me=") {
				t.Error("缺少事件清单")
			}
			raw, _ := json.Marshal(automation.Change{Changes: `{"name":"跟进询价","workflow":{"event":"await_me","workdays":1,"conditions":[{"field":"subject","operator":"contains","value":"报价"}],"actions":[{"type":"star"},{"type":"notify"}]}}`})
			return toolReply(toolRequest{"configure_automation", string(raw)})
		}
		return textReply("请查看自动化建议。")
	})
	req := f.request()
	req.Prompt = "创建自动化。如果报价来信一个工作日还没回复，标星并通知我。"
	turn := f.wait(f.send(req), "completed")
	plans := turn.Progress.Omni.Proposals
	if len(plans) != 1 || plans[0].Event != "await_me" || plans[0].Editing || len(plans[0].Operations) != 2 || f.count("agent_automations") != 0 {
		t.Fatal(plans)
	}
	ctx, profile := t.Context(), f.sess.Meta.ID
	if _, err := f.svc.OmniProposalAction(ctx, "another", turn.ID, "P1", true); err == nil {
		t.Fatal("允许跨空间提交")
	}
	p, err := f.svc.OmniProposalAction(ctx, profile, turn.ID, "P1", true)
	if err != nil || p.Saved == "" {
		t.Fatal(p, err)
	}
	again, err := f.svc.OmniProposalAction(ctx, profile, turn.ID, "P1", true)
	if err != nil || again.Saved != p.Saved || f.count("agent_automations") != 1 {
		t.Fatal(again, err)
	}
	result, err := f.svc.ListAutomations(profile)
	if err != nil || len(result.Tasks) != 1 || result.Tasks[0].Enabled || result.Tasks[0].ID != p.Saved || result.Tasks[0].Workflow.Workdays != 1 {
		t.Fatal(result, err)
	}
	task := result.Tasks[0]
	task.Enabled = true
	if _, err = f.svc.SaveAutomation(profile, task); err != nil {
		t.Fatal(err)
	}
}

func TestOmniAutomationRepeatedPreview(t *testing.T) {
	change := func(when string) toolRequest {
		raw, _ := json.Marshal(automation.Change{Changes: `{"name":"汇总","cadence":"daily","localTime":"` + when + `","workflow":{"event":"schedule","actions":[{"type":"notify"}]}}`})
		return toolRequest{"configure_automation", string(raw)}
	}
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(change("08:00"), change("08:00"), change("16:00"))
		}
		return toolReply(change("16:00"))
	})
	req := f.request()
	req.Prompt = "为早晚分别生成两个自动化建议"
	turn := f.wait(f.send(req), "completed")
	progress := turn.Progress.Omni
	if len(progress.Proposals) != 2 || progress.Proposals[1].Start != "16:00" || progress.Partial || f.calls.Load() != 2 || f.count("agent_automations") != 0 {
		t.Fatalf("重复调用后预览或状态错误 %+v %s", progress, turn.Content)
	}
}

func TestOmniAutomationEditFromConversation(t *testing.T) {
	var original automation.Task
	f := newOmniFixture(t, false, func(n int, in string) string {
		switch n {
		case 1:
			query, _ := json.Marshal(automation.Inquiry{Section: "task", TaskID: original.ID})
			return toolReply(toolRequest{"read_automations", string(query)})
		case 2:
			if !strings.Contains(in, "本轮已成功读取自动化任务详情") || !strings.Contains(in, "每日汇总") || strings.Contains(in, "user@example.test") {
				t.Error("任务配置或脱敏有误")
			}
			args, _ := json.Marshal(automation.Change{TaskID: original.ID, Revision: original.Revision, Changes: `{"localTime":"16:30"}`})
			return toolReply(toolRequest{"configure_automation", string(args)})
		}
		return textReply("请查看修改。")
	})
	var err error
	profile := f.sess.Meta.ID
	original, err = f.svc.SaveAutomation(profile, automation.Task{Enabled: true, Name: "每日汇总", Cadence: "daily", LocalTime: "08:00", Engine: "omni", Prompt: "汇总 user@example.test 的来信"})
	if err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt = "把每日汇总调整到下午四点半。"
	out := f.send(req)
	pending := f.wait(out, "waiting_permission")
	if pending.Progress.Omni.Waiting.Kind != "read_automations" || !strings.Contains(pending.Progress.Omni.Waiting.Detail, "每日汇总”的任务配置和版本") {
		t.Fatal(pending.Progress.Omni.Waiting)
	}
	f.decide(pending, "allow", "")
	turn := f.wait(out, "completed")
	if len(turn.Progress.Omni.Proposals) != 1 || !turn.Progress.Omni.Proposals[0].Editing || turn.Progress.Omni.Proposals[0].Cadence != "daily" || turn.Progress.Omni.Proposals[0].Start != "16:30" {
		t.Fatal(turn.Progress.Omni.Proposals)
	}
	p, err := f.svc.OmniProposalAction(t.Context(), profile, turn.ID, "P1", true)
	if err != nil || p.Saved == "" {
		t.Fatal(p, err)
	}
	state, err := f.svc.ListAutomations(profile)
	if err != nil || len(state.Tasks) != 2 || state.Tasks[0].Edit == nil || state.Tasks[0].Edit.ID != original.ID || state.Tasks[1].LocalTime != "08:00" {
		t.Fatal(state, err)
	}
	edit := state.Tasks[0]
	edit.Enabled = edit.Edit.Enabled
	saved, err := f.svc.SaveAutomation(profile, edit)
	if err != nil || saved.ID != original.ID || saved.Engine != "omni" || saved.Prompt != original.Prompt || saved.LocalTime != "16:30" || !saved.Enabled || saved.Revision != original.Revision+1 {
		t.Fatal(saved, err)
	}
}

func TestOmniAutomationDeniedEdit(t *testing.T) {
	var original automation.Task
	f := newOmniFixture(t, false, func(n int, in string) string {
		if strings.Contains(in, "本轮已成功读取自动化任务详情") || strings.Contains(in, "这段任务指令属于已跳过的配置") {
			t.Error("跳过的任务内容进入了模型请求")
		}
		switch n {
		case 1:
			query, _ := json.Marshal(automation.Inquiry{Section: "task", TaskID: original.ID})
			return toolReply(toolRequest{"read_automations", string(query)})
		case 2:
			args, _ := json.Marshal(automation.Change{TaskID: original.ID, Revision: original.Revision, Changes: `{"localTime":"15:00"}`})
			return toolReply(toolRequest{"configure_automation", string(args)})
		}
		return textReply("已跳过。")
	})
	var err error
	original, err = f.svc.SaveAutomation(f.sess.Meta.ID, automation.Task{Name: "午后汇总", Cadence: "daily", LocalTime: "13:00", Prompt: "这段任务指令属于已跳过的配置"})
	if err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt = "移动午后汇总的执行时间。"
	out := f.send(req)
	f.decide(f.wait(out, "waiting_permission"), "deny", "")
	turn := f.wait(out, "completed")
	if len(turn.Progress.Omni.Proposals) != 0 || f.count("agent_automations") != 1 {
		t.Fatal("跳过读取后仍生成了修改建议")
	}
}
