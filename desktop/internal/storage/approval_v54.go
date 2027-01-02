package storage

import (
	"database/sql"
	"time"
)

const approvalVersion = 54

func migrateApprovalVersion(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS mcp_approval_versions(
 approval_id TEXT PRIMARY KEY REFERENCES mcp_send_approvals(id) ON DELETE CASCADE,
 version TEXT NOT NULL);
 CREATE INDEX IF NOT EXISTS idx_approval_draft ON mcp_send_approvals(draft_id,state,expires_at);
 CREATE INDEX IF NOT EXISTS idx_activity_replay ON automation_activity(replay);
 CREATE TRIGGER IF NOT EXISTS reject_removed_draft AFTER DELETE ON drafts BEGIN
 UPDATE mcp_send_approvals SET state='rejected',resolved_at=CAST(unixepoch('subsec')*1000 AS INTEGER)
 WHERE draft_id=OLD.id AND state='pending_approval'; END;`); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, approvalVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
