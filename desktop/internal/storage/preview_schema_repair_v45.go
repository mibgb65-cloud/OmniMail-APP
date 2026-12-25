package storage

import (
	"database/sql"
	"time"
)

const previewSchemaRepairVersion = 45

// 预览版工作空间已登记后续版本号，却缺少或滞后于正式版的部分结构。
// 按各迁移的幂等建表逻辑补齐提醒、已回复、HTML 修复、索引与触发器。
func migratePreviewSchemaRepair(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureMailWorkflowsSchema(tx); err != nil {
		return err
	}
	if err := ensureMailCountsSchema(tx); err != nil {
		return err
	}
	// 交叉升级可能单独补跑 v45。若 v46 已登记，本次重建的计数表也要在提交前完成核对。
	var countsChecked bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=?)`,
		folderCountRepairVersion).Scan(&countsChecked); err != nil {
		return err
	}
	if countsChecked {
		if err := reconcileFolderCounts(tx); err != nil {
			return err
		}
	}
	if err := ensureOmniRunsSchema(tx); err != nil {
		return err
	}
	if err := ensureAutomationSchema(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`,
		previewSchemaRepairVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
