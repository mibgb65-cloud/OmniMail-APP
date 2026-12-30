package services

import (
	"testing"

	"omnimail/internal/automation"
)

func TestPausedOmniAutomationRunsNow(t *testing.T) {
	f := newOmniFixture(t, false, func(int, string) string { return textReply("任务完成") })
	task, err := f.svc.SaveAutomation("personal", automation.Task{
		Engine: "omni", Enabled: true, Name: "检查", Prompt: "测试", Cadence: "daily", LocalTime: "06:10",
	})
	if err != nil {
		t.Fatal(err)
	}
	paused, err := f.svc.SaveAutomation("personal", automation.Task{
		ID: task.ID, Revision: task.Revision, Engine: "omni", Enabled: false,
		Name: "检查", Prompt: "测试", Cadence: "daily", LocalTime: "06:10",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = f.svc.RunAutomationNow("personal", paused.ID, paused.Revision); err != nil {
		t.Fatal(err)
	}
	if run := awaitRun(t, f.svc, "completed"); f.calls.Load() != 1 || run.Status != "completed" {
		t.Fatal("暂停后立即运行未使用原有模型绑定", run, f.calls.Load())
	}
}
