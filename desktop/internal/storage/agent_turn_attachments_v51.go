package storage

import (
	"database/sql"
	"time"
)

const agentTurnAttachmentsVersion = 51

func migrateAgentTurnAttachments(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	has, err := tableHasColumn(tx, "agent_turns", "attachments_json")
	if err != nil {
		return err
	}
	if !has {
		if _, err = tx.Exec(`ALTER TABLE agent_turns ADD COLUMN attachments_json TEXT NOT NULL DEFAULT '[]'`); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		agentTurnAttachmentsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
