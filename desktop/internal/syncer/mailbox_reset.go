package syncer

import (
	"context"
	"database/sql"

	"omnimail/internal/mailproto"
)

func resetMailboxMessages(ctx context.Context, db *sql.DB, mb backfillMailboxRow, changes *syncMessageChanges) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var validity uint32
	if err := tx.QueryRowContext(ctx, `SELECT uid_validity FROM remote_mailboxes WHERE id=?`, mb.ID).Scan(&validity); err != nil {
		return err
	}
	if validity != mb.UIDValidity {
		return errBackfillMailboxChanged
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM imap_body_retries WHERE mailbox_id=?", mb.ID); err != nil {
		return err
	}
	var merged []string
	if err := recoverMissingMoves(tx, mb.AccountID, mb.ID, nil, &merged); err != nil {
		return err
	}
	ids, err := deleteMailboxMessages(tx, mb.AccountID, mb.ID, "")
	if err != nil {
		return err
	}
	return commitMailboxReset(tx, changes, append(ids, merged...))
}

func changeMailboxValidity(ctx context.Context, db *sql.DB, mb backfillMailboxRow, validity, total uint32, changes *syncMessageChanges) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE remote_mailboxes SET uid_validity=?, last_uid=0, oldest_uid=0, history_exhausted=0,
		total_count=? WHERE id=? AND uid_validity=?`, validity, total, mb.ID, mb.UIDValidity)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errBackfillMailboxChanged
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM imap_body_retries WHERE mailbox_id=?", mb.ID); err != nil {
		return err
	}
	var ids []string
	if mb.UIDValidity != 0 {
		ids, err = deleteMailboxMessages(tx, mb.AccountID, mb.ID, mb.RemoteName)
		if err != nil {
			return err
		}
	}
	return commitMailboxReset(tx, changes, ids)
}

func deleteMailboxMessages(tx *sql.Tx, accountID, mbID, oldNamespace string) ([]string, error) {
	if oldNamespace != "" {
		// UIDValidity 改变时，旧 UID 即使尚在操作队列中也不能继续发给服务端。
		if _, err := tx.Exec(`DELETE FROM imap_op_queue WHERE account_id=? AND remote_mailbox=?`, accountID, oldNamespace); err != nil {
			return nil, err
		}
	}
	query := `DELETE FROM messages WHERE account_id=? AND remote_mailbox_id=?`
	args := []any{accountID, mbID}
	if oldNamespace == "" {
		query += removableMissingMessage
	}
	rows, err := tx.Query(query+` RETURNING id,thread_id`, args...)
	if err != nil {
		return nil, err
	}
	tids := map[string]bool{}
	var ids []string
	for rows.Next() {
		var id, tid string
		if err := rows.Scan(&id, &tid); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
		tids[tid] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM messages_fts WHERE message_id=?`, id); err != nil {
			return nil, err
		}
	}
	for tid := range tids {
		if err := mailproto.RefreshThreadStats(tx, tid); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

func commitMailboxReset(tx *sql.Tx, changes *syncMessageChanges, ids []string) error {
	if err := tx.Commit(); err != nil {
		return err
	}
	if changes != nil {
		changes.removed = append(changes.removed, ids...)
	}
	return nil
}
