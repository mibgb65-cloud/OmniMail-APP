package storage

import (
	"database/sql"
	"time"

	"omnimail/internal/mailfolders/importpath"
)

const importFoldersVersion = 55

// 延用 v33 的来源记录。收件箱等系统目录在不同邮箱中共用逻辑名，
// 不再要求每封导入邮件都挂在独立的 PST 目录下。删除邮件仍会级联清除记录。
func migrateImportFolders(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ready, err := txHasAllColumns(tx, "pst_messages", "kind", "text_only", "incomplete")
	if err != nil {
		return err
	}
	if !ready {
		if _, err = tx.Exec(`CREATE TABLE import_records (
 message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
 folder_id TEXT NOT NULL, fingerprint TEXT NOT NULL, job_id TEXT NOT NULL,
 pending_box TEXT NOT NULL DEFAULT '', kind TEXT NOT NULL DEFAULT 'pst',
 text_only INTEGER NOT NULL DEFAULT 0, incomplete INTEGER NOT NULL DEFAULT 0);
 INSERT INTO import_records(message_id,folder_id,fingerprint,job_id,pending_box)
 SELECT message_id,folder_id,fingerprint,job_id,pending_box FROM pst_messages;
 DROP TABLE pst_messages;
 ALTER TABLE import_records RENAME TO pst_messages;
 CREATE INDEX idx_pst_source ON pst_messages(folder_id,fingerprint);
 CREATE INDEX idx_pst_pending ON pst_messages(pending_box) WHERE pending_box<>'';
 CREATE INDEX idx_pst_batch ON pst_messages(job_id,folder_id,message_id);`); err != nil {
			return err
		}
	}
	hasKind, err := txHasAllColumns(tx, "pst_folders", "kind")
	if err != nil {
		return err
	}
	if !hasKind {
		if _, err = tx.Exec(`ALTER TABLE pst_folders ADD COLUMN kind TEXT NOT NULL DEFAULT 'pst'`); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_local_folders ON pst_folders(account_id,path COLLATE NOCASE);
 CREATE INDEX IF NOT EXISTS idx_import_pst_fingerprint ON pst_messages(fingerprint) WHERE kind='pst'`); err != nil {
		return err
	}
	// 部分旧库只有邮件位置。收到原件时按邮箱、目录和编号精确查找可关联的本机副本。
	hasID, err := txHasAllColumns(tx, "messages", "account_id", "folder", "rfc_message_id", "remote_uid", "remote_mailbox_id")
	if err != nil {
		return err
	}
	if hasID {
		if _, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_local_import_targets ON messages(account_id,folder,rfc_message_id)
 WHERE remote_uid=0 AND remote_mailbox_id=''`); err != nil {
			return err
		}
	}
	if !ready || !hasKind {
		if err = flattenLocalOutlook(tx); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(?,?)`, importFoldersVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

// 只整理尚未同步的旧版 Outlook 存档。已经创建的线上树、待确认的上传以及用户移动过的邮件保留原位置。
func flattenLocalOutlook(tx *sql.Tx) error {
	rows, err := tx.Query(`SELECT f.id,f.account_id,f.path,EXISTS(SELECT 1 FROM messages m WHERE m.account_id=f.account_id AND m.folder=f.id) FROM pst_folders f
 WHERE f.cloud_id='' AND f.path LIKE 'Outlook - %'
 AND NOT EXISTS(SELECT 1 FROM pst_messages p WHERE p.folder_id=f.id AND p.pending_box<>'')
 ORDER BY f.path`)
	if err != nil {
		return err
	}
	type entry struct {
		id, account, path string
		hasMail           bool
	}
	var old []entry
	for rows.Next() {
		var e entry
		if err = rows.Scan(&e.id, &e.account, &e.path, &e.hasMail); err != nil {
			rows.Close()
			return err
		}
		old = append(old, e)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	refreshUnread := false
	for _, e := range old {
		path := importpath.Outlook(e.path)
		target := importpath.Role(path)
		if path == "" || importpath.OutlookContainer(path) && !e.hasMail {
			target = "inbox"
		}
		if target == "" {
			err = tx.QueryRow(`SELECT m.local_folder FROM remote_mailboxes m JOIN imap_folders f ON f.mailbox_id=m.id
 WHERE m.account_id=? AND f.present=1 AND f.selectable=1 AND m.local_folder LIKE 'imap:%'
 AND replace(m.remote_name,f.delimiter,'/')=? COLLATE NOCASE
 UNION ALL SELECT id FROM pst_folders WHERE account_id=? AND path=? COLLATE NOCASE AND id<>? AND cloud_id='' LIMIT 1`,
				e.account, path, e.account, path, e.id).Scan(&target)
			if err == sql.ErrNoRows {
				if _, err = tx.Exec(`UPDATE pst_folders SET path=? WHERE id=?`, path, e.id); err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
		}
		if _, err = tx.Exec(`UPDATE messages SET folder=? WHERE account_id=? AND folder=? AND remote_uid=0 AND remote_mailbox_id='' AND remote_msg_id=''`, target, e.account, e.id); err != nil {
			return err
		}
		if e.hasMail && (target == "spam" || target == "trash") {
			refreshUnread = true
		}
		if _, err = tx.Exec(`UPDATE pst_messages SET folder_id=? WHERE folder_id=?`, target, e.id); err != nil {
			return err
		}
		if _, err = tx.Exec(`DELETE FROM pst_folders WHERE id=? AND NOT EXISTS(SELECT 1 FROM messages WHERE folder=?)`, e.id, e.id); err != nil {
			return err
		}
	}
	// 移出自定义目录的未读邮件进入垃圾邮件或回收站后，从原会话的未读数中扣除。
	if refreshUnread {
		_, err = tx.Exec(`UPDATE threads SET unread_count=(SELECT count(*) FROM messages m
 WHERE m.thread_id=threads.id AND m.is_unread=1 AND m.folder NOT IN ('spam','trash'))
 WHERE id IN (SELECT m.thread_id FROM messages m JOIN pst_messages p ON p.message_id=m.id
 WHERE m.folder IN ('spam','trash') AND m.is_unread=1 AND p.kind='pst' AND m.remote_uid=0 AND m.remote_mailbox_id='')`)
	}
	return err
}
