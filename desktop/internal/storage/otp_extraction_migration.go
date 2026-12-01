package storage

import (
	"database/sql"
	"time"
)

const otpMigrationVersion = 12

func migrateOtpExtraction(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	found, err := tableHasColumn(tx, "messages", "otp_json")
	if err != nil {
		return err
	}
	if !found {
		if _, err := tx.Exec(`ALTER TABLE messages ADD COLUMN otp_json TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`, otpMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
