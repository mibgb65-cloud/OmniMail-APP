package storage

import (
	"database/sql"
	"time"
)

const omniAutomationVersion = 39

// 早期工作空间已登记 v38，却还没有自动化设置和提案表。后期 v38 已有的配置需保留。
func migrateOmniAutomation(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS omni_automation_settings (
		task_id TEXT PRIMARY KEY REFERENCES agent_automations(id) ON DELETE CASCADE,
		target TEXT NOT NULL, revision INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS omni_proposals (
		run_id TEXT NOT NULL REFERENCES omni_runs(id) ON DELETE CASCADE,
		ref TEXT NOT NULL, result TEXT NOT NULL, PRIMARY KEY(run_id,ref)
	)`); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`,
		omniAutomationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
