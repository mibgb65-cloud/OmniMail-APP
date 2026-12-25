package storage

import (
	"database/sql"
	"time"
)

const mailChatVersion = 42

// 旧工作空间的近期问答仍可直接读取。超出首页的完整轮次按邮件归档。
func migrateMailChat(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS ai_chat_archive (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
		turns_json TEXT NOT NULL CHECK(json_valid(turns_json))
	)`); err != nil {
		return err
	}
	if _, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_ai_chat_archive_mail ON ai_chat_archive(message_id, id)`); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, mailChatVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
