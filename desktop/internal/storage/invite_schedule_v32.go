package storage

import (
	"database/sql"
	"time"
)

const inviteScheduleVersion = 32

func migrateInviteSchedule(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	hasSchedule, err := tableHasColumn(tx, "calendar_events", "schedule_json")
	if err != nil {
		return err
	}
	if !hasSchedule {
		if _, err := tx.Exec(`ALTER TABLE calendar_events ADD COLUMN schedule_json TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	// 仅登记升级前的候选原件，解压与重新解析由工作空间在后台分批执行。
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS pending_invite_repairs (
		message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE
	)`); err != nil {
		return err
	}
	ready, err := txHasAllColumns(tx, "messages", "id", "raw_headers", "raw_blob_sha256", "meeting_invite_json", "folder", "received_at")
	if err != nil {
		return err
	}
	if ready {
		_, err = tx.Exec(`INSERT OR IGNORE INTO pending_invite_repairs(message_id)
			SELECT id FROM messages WHERE raw_blob_sha256<>'' AND folder NOT IN ('spam','trash','drafts')
			AND (meeting_invite_json<>'' OR raw_headers LIKE '%multipart/%' OR raw_headers LIKE '%calendar%'
				OR raw_headers LIKE '%.ics%') ORDER BY received_at DESC`)
		if err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`, inviteScheduleVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
