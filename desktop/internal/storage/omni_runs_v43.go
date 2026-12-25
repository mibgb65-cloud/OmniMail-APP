package storage

import (
	"database/sql"
	"time"
)

const omniRunsVersion = 43

// 任务与两条会话消息一起提交。挂起后保留当前检查点，终态释放同一会话的写入权。
func migrateOmniRuns(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureOmniRunsSchema(tx); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, omniRunsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

// ensureOmniRunsSchema 建齐 Omni 运行、步骤、审批动作与模型选择结构，供 v43 与旧结构修复复用。
func ensureOmniRunsSchema(tx *sql.Tx) error {
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS omni_runs(
   id TEXT PRIMARY KEY REFERENCES agent_turns(id) ON DELETE CASCADE,
   session_id TEXT NOT NULL REFERENCES agent_sessions(id) ON DELETE CASCADE,
   user_id TEXT NOT NULL REFERENCES agent_turns(id) ON DELETE CASCADE,
   submission TEXT NOT NULL UNIQUE, scope TEXT NOT NULL, target TEXT NOT NULL,
   status TEXT NOT NULL, seq INTEGER NOT NULL, checkpoint TEXT NOT NULL CHECK(json_valid(checkpoint)),
   memory TEXT NOT NULL DEFAULT '', updated_at INTEGER NOT NULL)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS omni_busy ON omni_runs(session_id)
   WHERE status IN ('running','waiting_permission','waiting_input','interrupted')`,
		`CREATE INDEX IF NOT EXISTS omni_memory ON omni_runs(session_id,scope,status)`,
		`CREATE TABLE IF NOT EXISTS omni_steps(
    run_id TEXT NOT NULL REFERENCES omni_runs(id) ON DELETE CASCADE,seq INTEGER NOT NULL,
    call_id TEXT NOT NULL,tool TEXT NOT NULL,status TEXT NOT NULL,created_at INTEGER NOT NULL,
    PRIMARY KEY(run_id,seq))`,
		`CREATE TABLE IF NOT EXISTS omni_actions(
   id TEXT PRIMARY KEY, run_id TEXT NOT NULL REFERENCES omni_runs(id) ON DELETE CASCADE, draft_id TEXT NOT NULL,
   version TEXT NOT NULL, approval_id TEXT UNIQUE, job_id TEXT UNIQUE)`,
		`CREATE INDEX IF NOT EXISTS omni_draft ON omni_actions(draft_id)`,
		`CREATE TRIGGER IF NOT EXISTS omni_approval_invalidate BEFORE DELETE ON omni_actions
  WHEN OLD.approval_id IS NOT NULL BEGIN
    UPDATE mcp_send_approvals SET state='rejected',resolved_at=CAST(unixepoch('subsec')*1000 AS INTEGER) WHERE id=OLD.approval_id AND state='pending_approval';
  END`,
		`CREATE TABLE IF NOT EXISTS omni_models(target TEXT PRIMARY KEY,mode TEXT NOT NULL)`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
