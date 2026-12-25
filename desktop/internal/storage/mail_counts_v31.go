package storage

import (
	"database/sql"
	"time"
)

const mailCountsVersion = 31

// 每个账户的文件夹最多 4 条计数。首次升级沿用覆盖索引，只读取文件夹和标志位。
const folderCountSeed = `SELECT coalesce(account_id,''), coalesce(folder,''), coalesce(is_unread,0), coalesce(is_starred,0), COUNT(*) FROM messages
 GROUP BY account_id, folder, is_unread, is_starred`

const addFolderCount = `
 INSERT INTO mail_folder_counts(account_id, folder, is_unread, is_starred, total)
 VALUES(coalesce(NEW.account_id,''), coalesce(NEW.folder,''), coalesce(NEW.is_unread,0), coalesce(NEW.is_starred,0), 1)
 ON CONFLICT(account_id, folder, is_unread, is_starred) DO UPDATE SET total=total+1;`

const subtractFolderCount = `
 UPDATE mail_folder_counts SET total=total-1 WHERE account_id=coalesce(OLD.account_id,'') AND folder=coalesce(OLD.folder,'')
  AND is_unread=coalesce(OLD.is_unread,0) AND is_starred=coalesce(OLD.is_starred,0);
 DELETE FROM mail_folder_counts WHERE account_id=coalesce(OLD.account_id,'') AND folder=coalesce(OLD.folder,'')
  AND is_unread=coalesce(OLD.is_unread,0) AND is_starred=coalesce(OLD.is_starred,0) AND total=0;`

func migrateMailCounts(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureMailCountsSchema(tx); err != nil {
		return err
	}
	if err := rebuildFolderCounts(tx); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, mailCountsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

func rebuildFolderCounts(tx *sql.Tx) error {
	_, err := tx.Exec(`DELETE FROM mail_folder_counts;
 INSERT INTO mail_folder_counts ` + folderCountSeed + `
 ON CONFLICT(account_id,folder,is_unread,is_starred) DO UPDATE SET total=total+excluded.total`)
	return err
}

// ensureMailCountsSchema 建齐计数表、HTML 修复队列及维护触发器，不重置现有计数。
func ensureMailCountsSchema(tx *sql.Tx) error {
	indexed, err := txHasAllColumns(tx, "attachments", "blob_sha256", "status")
	if err != nil {
		return err
	}
	if indexed {
		if _, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_att_cache_hash ON attachments(blob_sha256) WHERE status='ready'`); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`
 CREATE TABLE IF NOT EXISTS mail_folder_counts (
   account_id TEXT NOT NULL, folder TEXT NOT NULL,
   is_unread INTEGER NOT NULL, is_starred INTEGER NOT NULL, total INTEGER NOT NULL,
   PRIMARY KEY(account_id,folder,is_unread,is_starred)
 ) WITHOUT ROWID;
 CREATE TABLE IF NOT EXISTS pending_html_repairs (
   message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE
 ) WITHOUT ROWID;
 CREATE TRIGGER IF NOT EXISTS mail_count_insert AFTER INSERT ON messages
 BEGIN ` + addFolderCount + ` END;
 CREATE TRIGGER IF NOT EXISTS mail_count_delete AFTER DELETE ON messages
 BEGIN ` + subtractFolderCount + ` END;
 CREATE TRIGGER IF NOT EXISTS mail_count_update AFTER UPDATE OF account_id,folder,is_unread,is_starred ON messages
 WHEN (OLD.account_id,OLD.folder,OLD.is_unread,OLD.is_starred) IS NOT (NEW.account_id,NEW.folder,NEW.is_unread,NEW.is_starred)
 BEGIN ` + subtractFolderCount + addFolderCount + ` END;`)
	return err
}
