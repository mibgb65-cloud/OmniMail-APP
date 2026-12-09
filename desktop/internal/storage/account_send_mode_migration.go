package storage

import (
	"database/sql"
	"time"
)

func migrateAccountSendMode(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	hasMode, err := tableHasColumn(tx, "accounts", "send_mode")
	if err != nil {
		return err
	}
	if !hasMode {
		if _, err := tx.Exec(`ALTER TABLE accounts ADD COLUMN send_mode TEXT NOT NULL DEFAULT 'smtp' CHECK(send_mode IN ('smtp','graph','receive-only'))`); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (7, ?)`, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
