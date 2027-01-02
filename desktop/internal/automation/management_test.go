package automation

import (
	"strings"
	"testing"
)

func TestManagementReviewTargetAndReplay(t *testing.T) {
	f := flows(t)
	task := f.save(Workflow{Event: "schedule"})
	op := func(target Task, command string, run int64) error {
		return Manage(t.Context(), f.db, target.ID, target.Revision, command, run, f.now)
	}
	if err := op(task, "run", 0); err != nil {
		t.Fatal(err)
	}
	f.expect("schedule")
	runs, err := HistoryPage(t.Context(), f.db, task.ID, 0)
	if err != nil || len(runs) != 1 || runs[0].Started == 0 || runs[0].Finished == 0 || runs[0].Actions[0] != "notify" {
		t.Fatal(runs, err)
	}
	original := runs[0]
	session, err := OpenRun(t.Context(), f.db, original.ID, "omni")
	if err != nil || session.AutomationID != task.ID {
		t.Fatal(session, err)
	}
	same, err := OpenRun(t.Context(), f.db, original.ID, "codex")
	if err != nil || same.ID != session.ID || same.Engine != "omni" {
		t.Fatal(same, err)
	}
	record, err := SessionRun(t.Context(), f.db, same.ID)
	if err != nil || record == nil || record.ID != original.ID || record.Engine != "" {
		t.Fatal(record, err)
	}
	change := Change{TaskID: task.ID, Revision: task.Revision, Changes: `{"operation":"pause"}`}
	proposal, err := PrepareChange(t.Context(), f.db, change, "omni", f.now)
	if err != nil {
		t.Fatal(err)
	}
	proposal.OriginTurn = "turn-1"
	proposal, err = ProposeChange(t.Context(), f.db, proposal, f.now, "turn-1", "AI", nil)
	if err != nil {
		t.Fatal(err)
	}
	f.count("SELECT count(*) FROM agent_automations WHERE enabled=1", 1)
	if _, err := Save(t.Context(), f.db, proposal, f.now); err == nil {
		t.Fatal("管理操作不能按编辑任务提交")
	}
	if err := op(proposal, "approve", 0); err != nil {
		t.Fatal(err)
	}
	if err := op(proposal, "approve", 0); err == nil {
		t.Fatal("重复确认")
	}
	task.Revision++
	for _, command := range []string{"archive", "restore", "resume"} {
		if err := op(task, command, 0); err != nil {
			t.Fatal(command, err)
		}
		task.Revision++
		if command == "archive" && op(task, "run", 0) == nil {
			t.Fatal("归档后可运行")
		}
	}
	if err := op(task, "retry", original.ID); err != nil {
		t.Fatal(err)
	}
	if err := op(task, "retry", original.ID); err == nil {
		t.Fatal("重复提交")
	}
	f.expect("schedule")
	runs, err = HistoryPage(t.Context(), f.db, task.ID, 0)
	if err != nil || len(runs) != 2 || runs[0].Replay != original.ID || runs[1].Changed {
		t.Fatal(runs, err)
	}
	task.Name = "新方案"
	task, err = Save(t.Context(), f.db, task, f.now)
	if err != nil || op(task, "retry", original.ID) == nil {
		t.Fatal("旧事件沿用了新配置", err)
	}
	earlier, err := HistoryPage(t.Context(), f.db, task.ID, runs[0].ID)
	if err != nil || len(earlier) != 1 || earlier[0].Name != original.Name || !earlier[0].Changed {
		t.Fatal(earlier, err)
	}
}

func TestTrialSavesOnlyNewTasks(t *testing.T) {
	f := flows(t)
	proposal, err := PrepareChange(t.Context(), f.db, Change{Changes: `{"name":"测试","workflow":{"event":"received","actions":[{"type":"star"}]}}`}, "codex", f.now)
	if err != nil {
		t.Fatal(err)
	}
	proposal, err = ProposeChange(t.Context(), f.db, proposal, f.now, "chat", "助手", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = SaveTrial(t.Context(), f.db, proposal, f.now); err == nil {
		t.Fatal("缺少样本")
	}
	f.count("SELECT count(*) FROM agent_automations WHERE proposed_by<>''", 1)
	f.mail("sample", f.now)
	saved, err := SaveTrial(t.Context(), f.db, proposal, f.now)
	if err != nil || saved.Enabled || saved.ProposedBy != "" {
		t.Fatal(saved, err)
	}
	f.expect("测试")
	if _, err = SaveTrial(t.Context(), f.db, saved, f.now); err == nil {
		t.Fatal("允许覆盖已采用的建议")
	}
}

func TestTrialDoesNotWriteOrChain(t *testing.T) {
	f := flows(t)
	f.mail("sample", f.now)
	task := f.save(Workflow{Event: "received", Actions: []Action{{Type: "star"}}})
	f.save(Workflow{Event: "task_completed", Target: task.ID})
	if err := Manage(t.Context(), f.db, task.ID, task.Revision, "trial", 0, f.now); err != nil {
		t.Fatal(err)
	}
	f.expect("received")
	f.count("SELECT count(*) FROM messages WHERE is_starred=1", 0)
	runs, err := History(t.Context(), f.db)
	if err != nil || len(runs) != 1 || !runs[0].Trial || runs[0].Count != 1 {
		t.Fatal(runs, err)
	}
	f.ingest("sample", "inbox")
	f.expect("received task_completed")
	f.count("SELECT count(*) FROM messages WHERE is_starred=1", 1)
}

func TestTaskExecutionValidation(t *testing.T) {
	f := flows(t)
	for _, engine := range []string{"codex", "claude", "codebuddy", "agy"} {
		task, err := Save(t.Context(), f.db, Task{Name: engine, Engine: engine, Options: &Options{Model: "custom-model", Access: "read"}, Prompt: "总结", Cadence: "daily", LocalTime: "12:20"}, f.now)
		if err != nil {
			t.Fatal(err)
		}
		if err = Manage(t.Context(), f.db, task.ID, task.Revision, "trial", 0, f.now); err != nil {
			t.Fatal(err)
		}
		job := f.claim()
		if job == nil || !job.Trial || job.Session.Engine != engine || job.Options.Model != "custom-model" || !strings.Contains(job.Prompt, "只读") {
			t.Fatal(job)
		}
		if err = Finish(t.Context(), f.db, job.ID, "failed", nil); err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{`{"operation":"run","name":"篡改"}`, `{"operation":"retry"}`, `{"options":{"access":"admin"}}`, `{"options":{"baseURL":"invalid"}}`} {
			if _, err = PrepareChange(t.Context(), f.db, Change{TaskID: task.ID, Revision: task.Revision, Changes: bad}, engine, f.now); err == nil {
				t.Fatal(bad)
			}
		}
	}
}
