package storage

import (
	"database/sql"
	"time"
)

const folderCountRepairVersion = 46

// 早期 v45 已补齐计数表和触发器，但缺失期间的变化没有回填。
// 移动和标记邮件不会影响总量，因此使用覆盖索引按四个维度一次性核对。
func migrateFolderCountRepair(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureMailCountsSchema(tx); err != nil {
		return err
	}
	if err := reconcileFolderCounts(tx); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`,
		folderCountRepairVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

func reconcileFolderCounts(tx *sql.Tx) error {
	var mismatch bool
	err := tx.QueryRow(`WITH expected AS MATERIALIZED (` + folderCountSeed + `)
 SELECT EXISTS(SELECT * FROM expected EXCEPT SELECT * FROM mail_folder_counts)
     OR EXISTS(SELECT * FROM mail_folder_counts EXCEPT SELECT * FROM expected)`).Scan(&mismatch)
	if err != nil || !mismatch {
		return err
	}
	return rebuildFolderCounts(tx)
}
