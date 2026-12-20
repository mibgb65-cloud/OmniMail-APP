package storage

import (
	"database/sql"
	"time"
)

const enterpriseDirectoryVersion = 30

func migrateEnterpriseDirectory(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
	CREATE TABLE IF NOT EXISTS enterprise_directory (
		account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
		revision INTEGER NOT NULL, updated_at INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS enterprise_members (
		account_id TEXT NOT NULL REFERENCES enterprise_directory(account_id) ON DELETE CASCADE,
		email TEXT NOT NULL, name TEXT NOT NULL, department TEXT NOT NULL, title TEXT NOT NULL,
		mobile TEXT NOT NULL, phone TEXT NOT NULL, fax TEXT NOT NULL, pinyin TEXT NOT NULL,
		aliases TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (account_id, email)
	) WITHOUT ROWID;
	INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		enterpriseDirectoryVersion, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	return tx.Commit()
}
