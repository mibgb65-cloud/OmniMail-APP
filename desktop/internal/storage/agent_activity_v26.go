package storage

import (
	"database/sql"
	"time"
)

const agentActivityVersion = 26

func migrateAgentActivity(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range []struct{ table, column, ddl string }{
		{"agent_sessions", "archived", `ALTER TABLE agent_sessions ADD COLUMN archived INTEGER NOT NULL DEFAULT 0`},
		{"agent_turns", "progress_json", `ALTER TABLE agent_turns ADD COLUMN progress_json TEXT NOT NULL DEFAULT ''`},
	} {
		exists, err := tableHasColumn(tx, item.table, item.column)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := tx.Exec(item.ddl); err != nil {
				return err
			}
		}
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`, agentActivityVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
