package storage

import (
	"database/sql"
	"time"
)

const automationRevisionVersion = 53

// 早期 v52 仅记录任务版本。以升级时的版本为界，防止旧记录按变更后的指令重跑。
func migrateAutomationRevision(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	has, err := tableHasColumn(tx, "automation_execution", "config_revision")
	if err != nil {
		return err
	}
	if !has {
		if _, err = tx.Exec(`ALTER TABLE automation_execution ADD COLUMN config_revision INTEGER NOT NULL DEFAULT 0;
 UPDATE automation_execution SET config_revision=(SELECT revision FROM agent_automations WHERE id=task_id);`); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`DROP TRIGGER IF EXISTS automation_snapshot;` + automationSnapshotSQL); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, automationRevisionVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
