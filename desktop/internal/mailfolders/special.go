package mailfolders

import (
	"database/sql"

	"omnimail/internal/mailproto"
)

// 已缓存的自定义目录被识别为系统目录时，沿用同一个远端路径和 UID 游标。
func promoteSpecialFolder(tx *sql.Tx, account string, box mailproto.DiscoveredMailbox, old string, stamp int64, updated *[]string) error {
	key := account + ":" + box.RemoteName
	res, err := tx.Exec(`UPDATE remote_mailboxes SET local_folder=? WHERE id=? AND account_id=? AND local_folder=?
 AND NOT EXISTS(SELECT 1 FROM imap_folders WHERE mailbox_id=? AND listed_at>?)`,
		box.LocalFolder, key, account, old, key, stamp)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err
	}
	// 已移出的邮件可能仍在等待写回，只迁移当前仍显示在旧目录里的记录。
	rows, err := tx.Query(`UPDATE messages SET folder=? WHERE account_id=? AND folder=? RETURNING id,thread_id`, box.LocalFolder, account, old)
	if err != nil {
		return err
	}
	threads := make(map[string]bool)
	for rows.Next() {
		var id, thread string
		if err := rows.Scan(&id, &thread); err != nil {
			rows.Close()
			return err
		}
		threads[thread] = true
		if updated != nil {
			*updated = append(*updated, id)
		}
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for id := range threads {
		if err := mailproto.RefreshThreadStats(tx, id); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`UPDATE pst_messages SET folder_id=? WHERE folder_id=? AND message_id IN (SELECT id FROM messages WHERE account_id=?)`, box.LocalFolder, old, account); err != nil {
		return err
	}
	_, err = tx.Exec(`UPDATE imap_op_queue SET target_folder=? WHERE account_id=? AND target_folder=? AND op_type='move'`, box.LocalFolder, account, old)
	return err
}
