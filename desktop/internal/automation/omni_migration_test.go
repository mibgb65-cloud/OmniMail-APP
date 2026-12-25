package automation

import (
	"testing"
	"time"

	"omnimail/internal/storage"
)

func TestAutomationSettingsUpgradeFromV38(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	now := time.Now()
	legacy, err := Save(ctx, db, Task{
		Engine: "codex", Name: "每日简报", Prompt: "汇总", Cadence: "daily", LocalTime: "09:00", Enabled: true,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	// 早期 v38 已登记版本，但还没有引擎设置表和提案记录表。
	if _, err := db.Exec(`DROP TABLE omni_automation_settings;
		DROP TABLE omni_proposals;
		DELETE FROM schema_migrations WHERE version > 38`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tasks, err := List(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0] != legacy {
		t.Fatal("升级后旧任务的引擎或计划发生变化", tasks)
	}
	if _, err := db.Exec(`SELECT run_id,ref,result FROM omni_proposals LIMIT 0`); err != nil {
		t.Fatal(err)
	}
	omni, err := Save(ctx, db, Task{
		Engine: "omni", ModelTarget: "test-model", ScopeVersion: 7,
		Name: "新任务", Prompt: "汇总", Cadence: "daily", LocalTime: "10:00",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	// 已有完整配置的后期 v38 也会升级，随后重新打开仍应保留模型及授权版本。
	if _, err := db.Exec(`DELETE FROM schema_migrations WHERE version=39`); err != nil {
		t.Fatal(err)
	}
	if err := storage.RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := RunNow(ctx, db, omni.ID, omni.Revision, now.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	job, err := Claim(ctx, db, "")
	if err != nil || job == nil || job.Session.Engine != "omni" || job.Target != omni.ModelTarget || job.Revision != omni.ScopeVersion {
		t.Fatal("升级后未保留 Omni AI 任务配置", err)
	}
}
