package storage

import (
	"database/sql"
	"time"
)

const automationExecutionVersion = 52

func migrateAutomationExecution(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
 CREATE TABLE IF NOT EXISTS automation_execution(
 task_id TEXT PRIMARY KEY REFERENCES agent_automations(id) ON DELETE CASCADE,
 engine TEXT NOT NULL, options TEXT NOT NULL CHECK(json_valid(options)),
 config_revision INTEGER NOT NULL, archived INTEGER NOT NULL DEFAULT 0, origin TEXT NOT NULL DEFAULT '', operation TEXT NOT NULL DEFAULT '', source INTEGER NOT NULL DEFAULT 0);
 CREATE TABLE IF NOT EXISTS automation_activity(
 run_id INTEGER PRIMARY KEY REFERENCES agent_automation_runs(id) ON DELETE CASCADE,
 name TEXT NOT NULL, revision INTEGER NOT NULL, engine TEXT NOT NULL DEFAULT '',
 provider TEXT NOT NULL DEFAULT '', model TEXT NOT NULL DEFAULT '', effort TEXT NOT NULL DEFAULT '',
 started INTEGER NOT NULL DEFAULT 0, finished INTEGER NOT NULL DEFAULT 0, replay INTEGER NOT NULL DEFAULT 0,
 actions TEXT NOT NULL DEFAULT '[]', trial INTEGER NOT NULL DEFAULT 0);
 CREATE INDEX IF NOT EXISTS idx_run_session ON agent_automation_runs(session_id) WHERE session_id<>'';
 CREATE INDEX IF NOT EXISTS idx_run_turn ON agent_automation_runs(turn_id) WHERE turn_id<>'';
 CREATE TABLE IF NOT EXISTS automation_receipts(
 run_id INTEGER NOT NULL REFERENCES agent_automation_runs(id) ON DELETE CASCADE,
 draft TEXT NOT NULL, approval TEXT NOT NULL, PRIMARY KEY(run_id,draft,approval));
` + automationSnapshotSQL + `
 CREATE TRIGGER IF NOT EXISTS automation_clock AFTER UPDATE OF status ON agent_automation_runs WHEN NEW.status<>OLD.status BEGIN
 UPDATE automation_activity SET
 started=CASE WHEN started=0 AND NEW.status='running' THEN CAST(unixepoch('subsec')*1000 AS INTEGER) ELSE started END,
 finished=CASE WHEN NEW.status IN ('completed','failed','cancelled','interrupted','skipped') THEN CAST(unixepoch('subsec')*1000 AS INTEGER) ELSE 0 END
 WHERE run_id=NEW.id;
 END;`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, automationExecutionVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

const automationSnapshotSQL = `
 CREATE TRIGGER IF NOT EXISTS automation_snapshot AFTER INSERT ON agent_automation_runs BEGIN
 INSERT INTO automation_activity(run_id,name,revision,finished,actions)
 SELECT NEW.id,a.name,a.revision,CASE WHEN NEW.status IN ('completed','failed','skipped','cancelled','interrupted') THEN NEW.queued_at ELSE 0 END,
 coalesce((SELECT json_group_array(json_extract(value,'$.type')) FROM automation_specs s,json_each(s.spec,'$.actions') WHERE s.task_id=a.id),'[]')
 FROM agent_automations a WHERE a.id=NEW.task_id;
 END;`
