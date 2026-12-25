package storage

import (
	"database/sql"
	"time"
)

const automationEditsVersion = 41

// 修改建议复用停用的待确认任务。保留原版本，确认时只更新原任务并沿用其历史。
func migrateAutomationEdits(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`CREATE TABLE IF NOT EXISTS automation_edits (
 proposal_id TEXT PRIMARY KEY REFERENCES agent_automations(id) ON DELETE CASCADE,
 task_id TEXT NOT NULL REFERENCES agent_automations(id) ON DELETE CASCADE,
 base_revision INTEGER NOT NULL CHECK (base_revision>0), CHECK(proposal_id<>task_id));
 CREATE INDEX IF NOT EXISTS idx_automation_edits_task ON automation_edits(task_id);
 CREATE TRIGGER IF NOT EXISTS automation_discard_edits BEFORE DELETE ON agent_automations
 BEGIN
   DELETE FROM agent_automations WHERE id IN (SELECT proposal_id FROM automation_edits WHERE task_id=OLD.id);
 END;
 CREATE INDEX IF NOT EXISTS idx_automation_ready ON agent_automation_runs(status,id);`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, automationEditsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
