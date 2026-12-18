package storage

import (
	"database/sql"
	"time"
)

const imapFoldersVersion = 28

func migrateIMAPFolders(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// 目录发现与 SELECT 游标分开保存，LIST 也能记录不可选的父级和空目录。
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS imap_folders (
 mailbox_id TEXT PRIMARY KEY REFERENCES remote_mailboxes(id) ON DELETE CASCADE,
 delimiter TEXT NOT NULL, selectable INTEGER NOT NULL, can_create INTEGER NOT NULL,
 present INTEGER NOT NULL, listed_at INTEGER NOT NULL
 );
 INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`, imapFoldersVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	// 早期精简库的 remote_mailboxes 可能仅有主键。
	ok, err := txHasAllColumns(tx, "remote_mailboxes", "account_id", "local_folder")
	if err != nil {
		return err
	}
	if !ok {
		return tx.Commit()
	}
	if _, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_mailboxes_folder ON remote_mailboxes(account_id,local_folder)`); err != nil {
		return err
	}
	return tx.Commit()
}
