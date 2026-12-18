package storage

import (
	"database/sql"
	"time"
)

const enterpriseMembersAliasesVersion = 34

// v30 的表结构后来补充了别名列，已执行过 v30 的空间需要补列并保留原目录。
func migrateEnterpriseMembersAliases(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	has, err := txHasAllColumns(tx, "enterprise_members", "aliases")
	if err != nil {
		return err
	}
	if !has {
		if _, err = tx.Exec(`ALTER TABLE enterprise_members ADD COLUMN aliases TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		enterpriseMembersAliasesVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
