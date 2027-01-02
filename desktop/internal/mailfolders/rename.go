package mailfolders

import (
	"database/sql"
	"strings"
	"time"
)

// RenameLocal 将目录树的 IMAP 路径统一迁移，保留本地文件夹标识、规则与邮件 UID。
func RenameLocal(db *sql.DB, f Folder, target string, remote map[string]bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`PRAGMA defer_foreign_keys=ON`); err != nil {
		return err
	}
	paths, _, err := catalogIDs(tx, f.AccountID)
	if err != nil {
		return err
	}
	if paths[f.Path] != f.ID {
		return invalid("文件夹已变动，请同步后重试")
	}
	for old := range paths {
		if old != f.Path && (f.Delimiter == "" || !strings.HasPrefix(old, f.Path+f.Delimiter)) {
			continue
		}
		next := target + strings.TrimPrefix(old, f.Path)
		// 有些服务器只改父目录。仅迁移服务器已经改名的子目录。
		if old != f.Path && (remote[old] || !remote[next]) {
			continue
		}
		oldKey, newKey := f.AccountID+":"+old, f.AccountID+":"+next
		if _, err = tx.Exec(`UPDATE remote_mailboxes SET id=?,remote_name=? WHERE account_id=? AND id=?`, newKey, next, f.AccountID, oldKey); err != nil {
			return err
		}
		if _, err = tx.Exec(`UPDATE imap_folders SET mailbox_id=?,listed_at=? WHERE mailbox_id=?`, newKey, time.Now().UnixNano(), oldKey); err != nil {
			return err
		}
		if _, err = tx.Exec(`UPDATE messages SET remote_mailbox_id=? WHERE account_id=? AND remote_mailbox_id=?`, newKey, f.AccountID, oldKey); err != nil {
			return err
		}
		if _, err = tx.Exec(`UPDATE pst_messages SET pending_box=? WHERE pending_box=? AND message_id IN (SELECT id FROM messages WHERE account_id=?)`, newKey, oldKey, f.AccountID); err != nil {
			return err
		}
		if _, err = tx.Exec(`UPDATE imap_op_queue SET remote_mailbox=? WHERE account_id=? AND remote_mailbox=?`, next, f.AccountID, old); err != nil {
			return err
		}
	}
	// 已经在线的父目录下也可能还有尚未上传的本机子目录。
	oldPath, newPath := slashPath(f.Path, f.Delimiter), slashPath(target, f.Delimiter)
	if _, err = tx.Exec(`UPDATE pst_folders SET path=? || substr(path,length(?)+1)
 WHERE account_id=? AND cloud_id='' AND instr(path,?)=1`, newPath, oldPath, f.AccountID, oldPath+"/"); err != nil {
		return err
	}
	return tx.Commit()
}

func ForgetEmpty(db *sql.DB, f Folder) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = checkEmpty(tx, f); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM remote_mailboxes WHERE account_id=? AND local_folder=? AND remote_name=?`, f.AccountID, f.ID, f.Path); err != nil {
		return err
	}
	return tx.Commit()
}
