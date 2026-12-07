package syncer

import (
	"context"
	"database/sql"
	"time"

	"github.com/emersion/go-imap/v2"
)

func storeSelectedIMAPMailbox(ctx context.Context, db *sql.DB, mb backfillMailboxRow, folder string,
	sel *imap.SelectData, exists bool, prevTotal uint32, changes *syncMessageChanges) (bool, uint32, error) {
	validity := sel.UIDValidity
	if validity == 0 {
		validity = mb.UIDValidity
	}
	reset := exists && validity != mb.UIDValidity
	if reset {
		if err := changeMailboxValidity(ctx, db, mb, validity, sel.NumMessages, changes); err != nil {
			return false, 0, err
		}
	}
	if exists && !reset && sel.NumMessages == 0 && prevTotal > 0 {
		if err := resetMailboxMessages(ctx, db, mb, changes); err != nil {
			return false, 0, err
		}
	}
	res, err := db.ExecContext(ctx, `INSERT INTO remote_mailboxes(id, account_id, remote_name, local_folder, uid_validity, total_count, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET local_folder=excluded.local_folder, total_count=excluded.total_count, updated_at=excluded.updated_at
		WHERE remote_mailboxes.uid_validity=excluded.uid_validity`,
		mb.ID, mb.AccountID, mb.RemoteName, folder, validity, sel.NumMessages, time.Now().UnixMilli())
	if err != nil {
		return false, 0, err
	}
	n, err := res.RowsAffected()
	if err == nil && n != 1 {
		err = errBackfillMailboxChanged
	}
	return reset, validity, err
}
