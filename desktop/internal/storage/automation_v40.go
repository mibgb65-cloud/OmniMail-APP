package storage

import (
	"database/sql"
	"time"
)

const workflowVersion = 40

func migrateWorkflows(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureAutomationSchema(tx); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, workflowVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
