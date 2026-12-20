package automation

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"omnimail/internal/storage"
)

func TestLegacyAutomationProfile(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "mail.db"))
	if err != nil {
		t.Fatal(err)
	}
	// 早期 v27 的自动化表没有提案来源列。
	_, err = db.Exec(`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL);
		INSERT INTO schema_migrations VALUES(27,1);
		CREATE TABLE agent_automations (
		 id TEXT PRIMARY KEY, name TEXT NOT NULL, prompt TEXT NOT NULL,
		 cadence TEXT NOT NULL, local_time TEXT NOT NULL, local_date TEXT NOT NULL, weekday INTEGER NOT NULL,
		 account_id TEXT NOT NULL, sender TEXT NOT NULL, subject TEXT NOT NULL,
		 enabled INTEGER NOT NULL, revision INTEGER NOT NULL, next_at INTEGER NOT NULL, updated_at INTEGER NOT NULL
		);
		INSERT INTO agent_automations VALUES('legacy','每日简报','汇总','daily','09:00','',0,'','','',1,4,12345,1);
		CREATE TABLE agent_automation_runs (
		 id INTEGER PRIMARY KEY AUTOINCREMENT, task_id TEXT NOT NULL REFERENCES agent_automations(id) ON DELETE CASCADE,
		 trigger_key TEXT NOT NULL, mail_id TEXT NOT NULL DEFAULT '', queued_at INTEGER NOT NULL,
		 status TEXT NOT NULL DEFAULT 'queued', reason TEXT NOT NULL DEFAULT '',
		 session_id TEXT NOT NULL DEFAULT '', turn_id TEXT NOT NULL DEFAULT '', UNIQUE(task_id,trigger_key)
		);
		INSERT INTO agent_automation_runs(task_id,trigger_key,queued_at,status) VALUES('legacy','run',1,'completed');`)
	if err != nil {
		db.Close()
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
	ctx := t.Context()
	var migrated bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=35)").Scan(&migrated); err != nil || !migrated {
		t.Fatal("提案来源迁移未登记", err)
	}
	tasks, err := List(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ProposedBy != "" || tasks[0].Revision != 4 || !tasks[0].Enabled || tasks[0].NextAt != 12345 {
		t.Fatal("旧任务的状态或计划已变更", tasks)
	}
	proposal, err := Propose(ctx, db, Task{Name: "提案", Prompt: "汇总", Cadence: "daily", LocalTime: "09:00"}, time.Now(), "test", "插件")
	if err != nil {
		t.Fatal(err)
	}
	for _, assignment := range []string{"enabled=1", "next_at=1"} {
		if _, err = db.Exec("UPDATE agent_automations SET "+assignment+" WHERE id=?", proposal.ID); err == nil {
			t.Fatalf("待确认的任务不能排期或启用：%s", assignment)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tasks, err = List(ctx, db)
	if err != nil || len(tasks) != 2 || tasks[0].ProposedBy != "插件" || tasks[1].ID != "legacy" {
		t.Fatal("重新打开应保留提案及旧任务", err, tasks)
	}
	runs, err := History(ctx, db)
	if err != nil || len(runs) != 1 || runs[0].TaskID != "legacy" || runs[0].Status != "completed" {
		t.Fatal("历史记录丢失", err, runs)
	}
}
