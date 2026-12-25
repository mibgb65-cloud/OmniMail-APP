package storage

import (
	"database/sql"
	"time"
)

const enterpriseSourceVersion = 47

// 旧空间只保留缓存。用户确认来源后才会为相应邮箱开启定时同步。
func migrateEnterpriseSource(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	has, err := txHasAllColumns(tx, "enterprise_directory", "source_url")
	if err != nil {
		return err
	}
	if !has {
		if _, err = tx.Exec(`ALTER TABLE enterprise_directory ADD COLUMN source_url TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		enterpriseSourceVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
