package storage

import (
	"database/sql"
	"time"
)

const automationProposalsVersion = 35

// 早期 v27 已经建表并登记版本，后续追加的提案列需要单独迁移。
func migrateAutomationProposals(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	has, err := tableHasColumn(tx, "agent_automations", "proposed_by")
	if err != nil {
		return err
	}
	if !has {
		_, err = tx.Exec(`ALTER TABLE agent_automations ADD COLUMN proposed_by TEXT NOT NULL DEFAULT ''
			CHECK (proposed_by='' OR (enabled=0 AND next_at=0))`)
		if err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		automationProposalsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
