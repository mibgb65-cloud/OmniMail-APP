package storage

import (
	"database/sql"
	"time"
)

const labelIndexMigrationVersion = 15

const messageLabelsReverseIndexDDL = `CREATE INDEX IF NOT EXISTS idx_msg_labels_label ON message_labels(label_id, message_id);`

func migrateLabelIndex(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(messageLabelsReverseIndexDDL); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		labelIndexMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
