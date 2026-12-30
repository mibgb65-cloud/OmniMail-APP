package services

import (
	"context"
	"strings"
	"testing"

	"omnimail/internal/automation"
)

func TestOmniAutomationRunCommandConfirmsAndExecutes(t *testing.T) {
	outputSeen := false
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			if !strings.Contains(input, `"name":"run_command"`) {
				t.Error("后台自动化缺少 run_command")
			}
			return toolReply(toolRequest{"run_command", `{"command":"echo omni-auto-shell-ok","timeoutSeconds":10}`})
		}
		if !strings.Contains(input, "omni-auto-shell-ok") || !strings.Contains(input, "退出码：0") {
			t.Error("模型未收到后台命令输出")
		}
		outputSeen = true
		return textReply("自动化命令已执行")
	})
	task, err := f.svc.SaveAutomation("personal", automation.Task{
		Engine: "omni", Enabled: true, Name: "命令任务", Prompt: "执行命令", Cadence: "daily", LocalTime: "06:10",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = f.svc.RunAutomationNow("personal", task.ID, task.Revision); err != nil {
		t.Fatal(err)
	}
	run := awaitRun(t, f.svc, "waiting_permission")
	turns, err := f.svc.GetSessionTurns(run.SessionID)
	if err != nil || len(turns) != 2 || turns[1].Progress == nil || turns[1].Progress.Omni.Waiting == nil ||
		turns[1].Progress.Omni.Waiting.Kind != "run_command" || !strings.Contains(turns[1].Progress.Omni.Waiting.Detail, "echo omni-auto-shell-ok") {
		t.Fatalf("后台命令未逐条确认：%+v %v", turns, err)
	}
	if f.calls.Load() != 1 {
		t.Fatal("确认前已继续执行", f.calls.Load())
	}
	if err = f.svc.ResolveRunDecision(context.Background(), turns[1].ID, turns[1].Progress.Omni.Seq, "allow", ""); err != nil {
		t.Fatal(err)
	}
	done := awaitRun(t, f.svc, "completed")
	if !outputSeen || f.calls.Load() != 2 || done.TurnID != run.TurnID {
		t.Fatalf("后台命令未继续完成：calls=%d turn=%s/%s", f.calls.Load(), done.TurnID, run.TurnID)
	}
	final, err := f.svc.GetSessionTurns(run.SessionID)
	if err != nil || len(final) != 2 || len(final[1].ToolTraces) != 1 || final[1].ToolTraces[0].ToolName != "run_command" || final[1].ToolTraces[0].Status != "allowed" {
		t.Fatalf("后台命令轨迹异常：%+v %v", final, err)
	}
}
