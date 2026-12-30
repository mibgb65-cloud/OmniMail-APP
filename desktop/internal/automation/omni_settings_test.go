package automation

import (
	"testing"
	"time"

	"omnimail/internal/storage"
)

func TestPausedOmniTaskKeepsModelBinding(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	now := time.Now()
	task, err := Save(ctx, db, Task{
		Engine: "omni", ModelTarget: "omni-model", ScopeVersion: 7, Enabled: true,
		Name: "摘要", Prompt: "汇总", Cadence: "daily", LocalTime: "09:00",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	paused, err := Save(ctx, db, Task{
		ID: task.ID, Revision: task.Revision, Engine: "omni", Enabled: false,
		Name: "摘要", Prompt: "汇总", Cadence: "daily", LocalTime: "09:00",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = RunNow(ctx, db, paused.ID, paused.Revision, now.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	job, err := Claim(ctx, db, "")
	if err != nil || job == nil || job.Session.Engine != "omni" || job.Target != "omni-model" || job.Revision != 7 {
		t.Fatal("暂停保存清空了模型绑定", job, err)
	}
}
