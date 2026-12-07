package storage

import (
	"database/sql"
	"time"
)

const accountSizeCoverMigrationVersion = 21

const accountMessageSizeCoverIndexDDL = `CREATE INDEX IF NOT EXISTS idx_msg_acc_size_cover
	ON messages(account_id, folder, is_unread, size_bytes);`

const attachmentReadySizeCoverIndexDDL = `CREATE INDEX IF NOT EXISTS idx_att_msg_ready_size
	ON attachments(message_id, size_bytes) WHERE status = 'ready';`

func txHasAllColumns(tx *sql.Tx, table string, cols ...string) (bool, error) {
	for _, col := range cols {
		ok, err := tableHasColumn(tx, table, col)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

func migrateAccountSizeCoverIndexes(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	hasMsgCols, err := txHasAllColumns(tx, "messages", "account_id", "folder", "is_unread", "size_bytes")
	if err != nil {
		return err
	}
	if hasMsgCols {
		if _, err := tx.Exec(accountMessageSizeCoverIndexDDL); err != nil {
			return err
		}
	}

	hasAttCols, err := txHasAllColumns(tx, "attachments", "message_id", "size_bytes", "status")
	if err != nil {
		return err
	}
	if hasAttCols {
		if _, err := tx.Exec(attachmentReadySizeCoverIndexDDL); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		accountSizeCoverMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
