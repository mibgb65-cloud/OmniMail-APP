package storage

import (
	"database/sql"
	"time"
)

const omniUploadsVersion = 50

func migrateOmniUploads(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`CREATE TABLE IF NOT EXISTS omni_uploads (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  size INTEGER NOT NULL,
  mime TEXT NOT NULL,
  sha256 TEXT NOT NULL,
  created_at INTEGER NOT NULL
 );
 CREATE INDEX IF NOT EXISTS idx_omni_uploads_created ON omni_uploads(created_at);`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		omniUploadsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
