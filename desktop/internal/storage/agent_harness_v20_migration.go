package storage

import (
	"database/sql"
	"fmt"
	"time"
)

const agentHarnessMigrationVersion = 20

const (
	agentSessionsTableDDL = `CREATE TABLE IF NOT EXISTS agent_sessions (
		id                TEXT PRIMARY KEY,
		engine            TEXT NOT NULL,
		title             TEXT NOT NULL,
		remote_session_id TEXT NOT NULL DEFAULT '',
		kb_dir            TEXT NOT NULL DEFAULT '',
		created_at        INTEGER NOT NULL,
		updated_at        INTEGER NOT NULL
	);`

	agentTurnsTableDDL = `CREATE TABLE IF NOT EXISTS agent_turns (
		id               TEXT PRIMARY KEY,
		session_id       TEXT NOT NULL REFERENCES agent_sessions(id) ON DELETE CASCADE,
		role             TEXT NOT NULL,
		skill_id         TEXT NOT NULL DEFAULT '',
		content          TEXT NOT NULL,
		reasoning_text   TEXT NOT NULL DEFAULT '',
		tool_traces_json TEXT NOT NULL DEFAULT '[]',
		status           TEXT NOT NULL DEFAULT 'completed',
		created_at       INTEGER NOT NULL
	);`

	agentTurnsSessionIdxDDL = `CREATE INDEX IF NOT EXISTS idx_agent_turns_session ON agent_turns(session_id, created_at ASC);`
)

func migrateAgentHarness(db *sql.DB) error {
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, ddl := range []string{agentSessionsTableDDL, agentTurnsTableDDL, agentTurnsSessionIdxDDL} {
		if _, err := tx.Exec(ddl); err != nil {
			return fmt.Errorf("执行 Agent v20 表迁移失败: %w", err)
		}
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		agentHarnessMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
