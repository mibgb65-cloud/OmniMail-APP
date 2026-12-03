package syncer

import (
	"database/sql"

	"omnimail/internal/mailproto"
)

func resetMailboxMessages(db *sql.DB, accountID, mbID, oldNamespace string, changes *syncMessageChanges) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if oldNamespace != "" {
		// UIDValidity 改变时，旧 UID 即使尚在操作队列中也不能继续发给服务端。
		if _, err := tx.Exec(`DELETE FROM imap_op_queue WHERE account_id=? AND remote_mailbox=?`, accountID, oldNamespace); err != nil {
			return err
		}
	}
	query := `DELETE FROM messages WHERE account_id=? AND remote_mailbox_id=?`
	args := []any{accountID, mbID}
	if oldNamespace == "" {
		query += ` AND remote_uid>0 AND folder=(SELECT local_folder FROM remote_mailboxes WHERE id=?)
			AND NOT EXISTS(SELECT 1 FROM imap_op_queue WHERE message_id=messages.id)`
		args = append(args, mbID)
	}
	rows, err := tx.Query(query+` RETURNING id,thread_id`, args...)
	if err != nil {
		return err
	}
	tids := map[string]bool{}
	var ids []string
	for rows.Next() {
		var id, tid string
		if err := rows.Scan(&id, &tid); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
		tids[tid] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM messages_fts WHERE message_id=?`, id); err != nil {
			return err
		}
	}
	for tid := range tids {
		if err := mailproto.RefreshThreadStats(tx, tid); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if changes != nil {
		changes.removed = append(changes.removed, ids...)
	}
	return nil
}
