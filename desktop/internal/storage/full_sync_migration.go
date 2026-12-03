package storage

import (
	"database/sql"
	"time"
)

const fullSyncJobsMigrationVersion = 14

const fullSyncJobsTableDDL = `CREATE TABLE IF NOT EXISTS full_sync_jobs (
	account_id     TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
	state          TEXT NOT NULL DEFAULT 'idle',
	include_junk   INTEGER NOT NULL DEFAULT 0,
	current_folder TEXT NOT NULL DEFAULT '',
	fetched_count  INTEGER NOT NULL DEFAULT 0,
	last_error     TEXT NOT NULL DEFAULT '',
	started_at     INTEGER NOT NULL DEFAULT 0,
	updated_at     INTEGER NOT NULL DEFAULT 0,
	completed_at   INTEGER NOT NULL DEFAULT 0
);`

func migrateFullSyncJobs(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(fullSyncJobsTableDDL); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		fullSyncJobsMigrationVersion,
		time.Now().UnixMilli(),
	); err != nil {
		return err
	}
	return tx.Commit()
}
