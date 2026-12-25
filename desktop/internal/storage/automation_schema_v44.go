package storage

import (
	"database/sql"
	"time"
)

const automationSchemaRepairVersion = 44

// 预览版工作空间已登记 v40 却使用较早的表结构，缺少 automation_specs.dirty 等结构。
// 邮件入库触发阈值触发器时报 no such column: dirty，这里按正式结构补齐后重装触发器。
func migrateAutomationSchemaRepair(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureAutomationDirtyColumn(tx); err != nil {
		return err
	}
	if err := ensureAutomationSchema(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`,
		automationSchemaRepairVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

func ensureAutomationDirtyColumn(tx *sql.Tx) error {
	exists, err := txHasTable(tx, "automation_specs")
	if err != nil || !exists {
		return err
	}
	hasDirty, err := tableHasColumn(tx, "automation_specs", "dirty")
	if err != nil || hasDirty {
		return err
	}
	_, err = tx.Exec(`ALTER TABLE automation_specs ADD COLUMN dirty INTEGER NOT NULL DEFAULT 1`)
	return err
}
