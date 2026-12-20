package storage

import (
	"database/sql"
	"time"
)

const agentAutomationsVersion = 27

func migrateAgentAutomations(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
 CREATE TABLE IF NOT EXISTS agent_automations (
   id TEXT PRIMARY KEY, name TEXT NOT NULL, prompt TEXT NOT NULL,
   cadence TEXT NOT NULL, local_time TEXT NOT NULL, local_date TEXT NOT NULL, weekday INTEGER NOT NULL,
   account_id TEXT NOT NULL, sender TEXT NOT NULL, subject TEXT NOT NULL,
   enabled INTEGER NOT NULL, revision INTEGER NOT NULL, next_at INTEGER NOT NULL, updated_at INTEGER NOT NULL,
   proposed_by TEXT NOT NULL DEFAULT '', CHECK (proposed_by='' OR (enabled=0 AND next_at=0))
 );
 CREATE INDEX IF NOT EXISTS idx_agent_automation_sender ON agent_automations(sender,account_id)
   WHERE enabled=1 AND cadence='mail';
 CREATE TABLE IF NOT EXISTS agent_automation_runs (
   id INTEGER PRIMARY KEY AUTOINCREMENT,
   task_id TEXT NOT NULL REFERENCES agent_automations(id) ON DELETE CASCADE,
   trigger_key TEXT NOT NULL, mail_id TEXT NOT NULL DEFAULT '', queued_at INTEGER NOT NULL,
   status TEXT NOT NULL DEFAULT 'queued', reason TEXT NOT NULL DEFAULT '',
   session_id TEXT NOT NULL DEFAULT '', turn_id TEXT NOT NULL DEFAULT '',
   UNIQUE(task_id,trigger_key)
 );
 CREATE INDEX IF NOT EXISTS idx_agent_run_history ON agent_automation_runs(task_id,id DESC);
 CREATE INDEX IF NOT EXISTS idx_agent_run_queue ON agent_automation_runs(status,id) WHERE status IN ('queued','running');`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`, agentAutomationsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
