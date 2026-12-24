package syncer

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"github.com/emersion/go-imap/v2"
)

const firstBodyRetry = 5 * time.Minute

// 先持久化补拉责任，随后才允许主游标越过缺口。普通同步已在 worker 中累计三轮。
func recordBodyFailure(db *sql.DB, opts syncMailboxOptions, mailbox string, uid imap.UID, attempts int) (bool, error) {
	if opts.ExpectedUIDValidity == nil || *opts.ExpectedUIDValidity == 0 {
		return false, errBackfillMailboxChanged
	}
	ctx := opts.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	due := time.Now().Add(firstBodyRetry).UnixMilli()
	var failures int
	err := db.QueryRowContext(ctx, `INSERT INTO imap_body_retries(mailbox_id,uid_validity,remote_uid,failures,retry_at)
        SELECT id,uid_validity,?,?,? FROM remote_mailboxes WHERE id=? AND uid_validity=?
        ON CONFLICT(mailbox_id,uid_validity,remote_uid) DO UPDATE SET
            failures=MAX(failures+1,excluded.failures),
            retry_at=CASE WHEN retry_at>0 THEN retry_at WHEN MAX(failures+1,excluded.failures)>=? THEN ? ELSE 0 END
        RETURNING failures`, uid, attempts, initialRetryTime(attempts, due), mailbox, *opts.ExpectedUIDValidity, maxIMAPBodyFailureCycles, due).Scan(&failures)
	if err == sql.ErrNoRows {
		return false, errBackfillMailboxChanged
	}
	return failures >= maxIMAPBodyFailureCycles, err
}

func initialRetryTime(attempts int, due int64) int64 {
	if attempts >= maxIMAPBodyFailureCycles {
		return due
	}
	return 0
}

func logPendingBody(db *sql.DB, opts syncMailboxOptions, account string, uid imap.UID) {
	AppendSyncLog(db, opts.ProfileDir, account, "IMAP", "warn", "message-fetch-skip", 0,
		fmt.Sprintf("UID=%d 连续 %d 轮正文拉取失败，已加入后台补拉队列", uid, maxIMAPBodyFailureCycles), "")
}

// 已排队的 UID 仅由补拉任务请求，仍留在原分片中参与连续进度计算。
func historyFetchTargets(ctx context.Context, db *sql.DB, mb backfillMailboxRow, chunk []imap.UID, skipped map[imap.UID]bool) ([]imap.UID, error) {
	rows, err := db.QueryContext(ctx, `SELECT remote_uid FROM imap_body_retries WHERE mailbox_id=? AND uid_validity=?
        AND retry_at>0 AND remote_uid BETWEEN ? AND ?`, mb.ID, mb.UIDValidity, slices.Min(chunk), slices.Max(chunk))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var uid imap.UID
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		skipped[uid] = true
	}
	if len(skipped) == 0 {
		return chunk, rows.Err()
	}
	targets := slices.DeleteFunc(slices.Clone(chunk), func(uid imap.UID) bool { return skipped[uid] })
	return targets, rows.Err()
}
