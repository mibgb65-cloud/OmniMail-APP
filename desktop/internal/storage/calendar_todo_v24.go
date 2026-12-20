package storage

import (
	"database/sql"
	"time"
)

const calendarTodoVersion = 24

// 完成状态属于本地用户，和邀请答复及会议状态分开存储。
func migrateCalendarTodo(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exists, err := tableHasColumn(tx, "calendar_events", "completed_at")
	if err != nil {
		return err
	}
	if !exists {
		if _, err = tx.Exec(`ALTER TABLE calendar_events ADD COLUMN completed_at INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`, calendarTodoVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
