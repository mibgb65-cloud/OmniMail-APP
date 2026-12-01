package storage

import (
	"database/sql"
	"fmt"
	"time"
)

func migrateMcpTables(db *sql.DB) error {
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmts := []string{
		`CREATE TABLE IF NOT EXISTS mcp_clients (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			preset TEXT NOT NULL DEFAULT 'generic',
			token_prefix TEXT NOT NULL,
			token_hash TEXT NOT NULL UNIQUE,
			scopes_json TEXT NOT NULL,
			allowed_account_ids_json TEXT NOT NULL DEFAULT '[]',
			send_policy TEXT NOT NULL DEFAULT 'approval',
			hourly_send_limit INTEGER NOT NULL DEFAULT 10,
			allow_otp_plaintext INTEGER NOT NULL DEFAULT 0,
			revoked_at INTEGER,
			last_used_at INTEGER,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS mcp_send_approvals (
			id TEXT PRIMARY KEY,
			client_id TEXT NOT NULL REFERENCES mcp_clients(id) ON DELETE CASCADE,
			client_name TEXT NOT NULL,
			draft_id TEXT NOT NULL,
			account_id TEXT NOT NULL,
			from_email TEXT NOT NULL,
			to_json TEXT NOT NULL,
			cc_json TEXT NOT NULL DEFAULT '[]',
			bcc_json TEXT NOT NULL DEFAULT '[]',
			subject TEXT NOT NULL,
			body_preview TEXT NOT NULL,
			state TEXT NOT NULL,
			outbox_job_id TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL,
			expires_at INTEGER NOT NULL,
			resolved_at INTEGER
		);`,
		`CREATE INDEX IF NOT EXISTS idx_mcp_approvals_state_exp ON mcp_send_approvals(state, expires_at);`,
		`CREATE TABLE IF NOT EXISTS mcp_audit_logs (
			id TEXT PRIMARY KEY,
			client_id TEXT NOT NULL DEFAULT '',
			client_name TEXT NOT NULL DEFAULT '',
			tool_name TEXT NOT NULL,
			target_summary TEXT NOT NULL,
			status TEXT NOT NULL,
			error_code TEXT NOT NULL DEFAULT '',
			draft_id TEXT NOT NULL DEFAULT '',
			approval_id TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_mcp_audit_created ON mcp_audit_logs(created_at DESC);`,
	}
	for _, ddl := range stmts {
		if _, err := tx.Exec(ddl); err != nil {
			return fmt.Errorf("执行 MCP v8 表迁移失败: %w", err)
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (8, ?)`, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

func migrateMcpClientDetectedPeer(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(mcp_clients);`)
	if err != nil {
		return err
	}
	hasCol := false
	for rows.Next() {
		var cid, notNull, pk int
		var name, cType string
		var dflt sql.NullString
		if rows.Scan(&cid, &name, &cType, &notNull, &dflt, &pk) == nil && name == "detected_client" {
			hasCol = true
		}
	}
	_ = rows.Close()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if !hasCol {
		if _, err := tx.Exec(`ALTER TABLE mcp_clients ADD COLUMN detected_client TEXT NOT NULL DEFAULT '';`); err != nil {
			return fmt.Errorf("执行 MCP v9 迁移失败: %w", err)
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (9, ?)`, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
