package storage

import (
	"database/sql"
	"time"
)

func ensureMailTranslationMigration(db *sql.DB) error {
	// 老版本把一次性邮件修复也记为 v5，不能仅凭版本号判定翻译表已经存在。
	var installed bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=5)
		AND EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='mail_translations')`).Scan(&installed); err != nil || installed {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS mail_repair_history(version INTEGER PRIMARY KEY,applied_at INTEGER NOT NULL);
		INSERT OR IGNORE INTO mail_repair_history(version,applied_at)
		SELECT version,applied_at FROM schema_migrations WHERE version=5`); err != nil {
		return err
	}
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS mail_translations (
		mail_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
		target_lang TEXT NOT NULL, provider TEXT NOT NULL, engine_key TEXT NOT NULL,
		include_subject INTEGER NOT NULL DEFAULT 1, source_lang TEXT NOT NULL DEFAULT 'auto',
		subject_translated TEXT NOT NULL DEFAULT '', segments_json TEXT NOT NULL DEFAULT '{}',
		total_segments INTEGER NOT NULL DEFAULT 0, completed_segments INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'partial', failure_message TEXT NOT NULL DEFAULT '',
		content_hash TEXT NOT NULL DEFAULT '', updated_at INTEGER NOT NULL,
		PRIMARY KEY(mail_id,target_lang,provider,engine_key,include_subject));
		CREATE INDEX IF NOT EXISTS idx_mail_translations_updated ON mail_translations(updated_at DESC);`); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR REPLACE INTO schema_migrations(version,applied_at) VALUES(5,?)`, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
