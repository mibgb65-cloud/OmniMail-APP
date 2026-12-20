package storage

import (
	"database/sql"
	"time"
)

const pstImportVersion = 33

func migratePSTImport(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// 本地归档独立于 IMAP LIST。只给当前批次解析出的来源授权上传，失败和取消后可重新选择原文件。
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS pst_folders (
 id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 path TEXT NOT NULL, job_id TEXT NOT NULL, cloud_id TEXT NOT NULL DEFAULT '',
 UNIQUE(account_id,path));
 CREATE TABLE IF NOT EXISTS pst_messages (
 message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
 folder_id TEXT NOT NULL REFERENCES pst_folders(id) ON DELETE CASCADE,
 fingerprint TEXT NOT NULL, job_id TEXT NOT NULL, pending_box TEXT NOT NULL DEFAULT '');
 CREATE INDEX IF NOT EXISTS idx_pst_source ON pst_messages(folder_id,fingerprint);
 CREATE INDEX IF NOT EXISTS idx_pst_pending ON pst_messages(pending_box) WHERE pending_box<>'';
 CREATE INDEX IF NOT EXISTS idx_pst_batch ON pst_messages(job_id,folder_id,message_id);
 INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`, pstImportVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
