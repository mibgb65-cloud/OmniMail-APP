package syncer

import (
	"database/sql"
	"omnimail/internal/security"
)

// 仅在回滚事务提交后，才通知工作区重新读取受影响的邮件和未读数。
func finishFlush(db *sql.DB, ops []queuedOp, opErr error) (int64, []string) {
	raw := queueIDs(ops)
	const which = ` WHERE id IN (SELECT value FROM json_each(?))`
	if opErr == nil {
		if res, err := db.Exec(`DELETE FROM imap_op_queue`+which, raw); err == nil {
			n, _ := res.RowsAffected()
			return n, nil
		}
		return 0, nil
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, nil
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`UPDATE imap_op_queue SET retry_count=retry_count+1,last_error=?`+which, security.RedactSensitive(opErr.Error()), raw); err != nil {
		return 0, nil
	}
	// 在原移动之后又发起其他移动时，保留最新的目标。
	rows, err := tx.Query(`UPDATE messages SET folder=(SELECT local_folder FROM remote_mailboxes WHERE id=messages.remote_mailbox_id)
        WHERE id IN (SELECT message_id FROM imap_op_queue WHERE id IN (SELECT value FROM json_each(?))
            AND op_type='move' AND retry_count>=3 AND target_folder=messages.folder)
        AND EXISTS(SELECT 1 FROM remote_mailboxes WHERE id=messages.remote_mailbox_id)
        RETURNING id`, raw)
	if err != nil {
		return 0, nil
	}
	var restored []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, nil
		}
		restored = append(restored, id)
	}
	rows.Close()
	if rows.Err() != nil {
		return 0, nil
	}
	refreshThreadsByMailIDs(tx, restored)
	if _, err = tx.Exec(`DELETE FROM imap_op_queue`+which+` AND retry_count>=3`, raw); err != nil {
		return 0, nil
	}
	if tx.Commit() != nil {
		return 0, nil
	}
	return 0, restored
}
