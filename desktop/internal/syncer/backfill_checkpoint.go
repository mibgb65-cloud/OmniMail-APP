package syncer

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var errBackfillMailboxChanged = errors.New("历史邮箱 UID 代际已变化，请重试")

func loadBackfillMailbox(ctx context.Context, db *sql.DB, id string) (backfillMailboxRow, error) {
	var mb backfillMailboxRow
	err := db.QueryRowContext(ctx, `SELECT id, account_id, remote_name, local_folder, uid_validity,
		oldest_uid, last_uid, total_count, remote_id, history_exhausted FROM remote_mailboxes WHERE id=?`, id).
		Scan(&mb.ID, &mb.AccountID, &mb.RemoteName, &mb.LocalFolder, &mb.UIDValidity, &mb.OldestUID,
			&mb.LastUID, &mb.TotalCount, &mb.RemoteID, &mb.Exhausted)
	return mb, err
}

func saveBackfillProgress(ctx context.Context, db *sql.DB, mb backfillMailboxRow, oldest, total uint32, exhausted bool) (backfillStep, error) {
	var step backfillStep
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return step, err
	}
	defer tx.Rollback()
	var current uint32
	var done bool
	err = tx.QueryRowContext(ctx, `SELECT oldest_uid,history_exhausted FROM remote_mailboxes WHERE id=? AND uid_validity=?`,
		mb.ID, mb.UIDValidity).Scan(&current, &done)
	if errors.Is(err, sql.ErrNoRows) {
		return step, errBackfillMailboxChanged
	}
	if err != nil {
		return step, err
	}
	moved := oldest > 0 && (current == 0 || oldest < current)
	if moved {
		current = oldest
	}
	flipped := exhausted && !done
	// 回填只移动低水位；增量 worker 独占高水位，避免跳过新信。
	_, err = tx.ExecContext(ctx, `UPDATE remote_mailboxes SET oldest_uid=?, history_exhausted=?, total_count=?, updated_at=?
		WHERE id=? AND uid_validity=?`, current, done || exhausted, total, time.Now().UnixMilli(), mb.ID, mb.UIDValidity)
	if err != nil {
		return step, err
	}
	if err := tx.Commit(); err != nil {
		return step, err
	}
	step.advanced = moved || flipped
	if flipped {
		step.addFolder(mb.LocalFolder)
	}
	return step, nil
}

func alignBackfillValidity(ctx context.Context, db *sql.DB, mb *backfillMailboxRow, validity, total uint32) error {
	if validity == 0 || mb.UIDValidity == validity {
		return nil
	}
	if err := changeMailboxValidity(ctx, db, *mb, validity, total, nil); err != nil {
		return err
	}
	mb.UIDValidity, mb.OldestUID, mb.LastUID, mb.Exhausted = validity, 0, 0, false
	return nil
}
