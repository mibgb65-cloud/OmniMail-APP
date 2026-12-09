package chatview

import (
	"context"
	"database/sql"

	"omnimail/internal/mailsignal"
)

const digestBatchLimit = 200

type digestSnapshot struct {
	id, sender, snippet, headers, text, html string
	key                                      digestKey
	digest                                   mailsignal.Digest
}

func BackfillMissingDigestsBatch(db *sql.DB, limit int) (int, error) {
	n, _, _, err := backfillDigests(context.Background(), db, limit, nil)
	return n, err
}

func backfillDigests(ctx context.Context, db *sql.DB, limit int, before *digestKey) (int, *digestKey, bool, error) {
	snapshots, err := readDigestSnapshots(ctx, db, max(1, min(limit, digestBatchLimit)), before)
	if err != nil || len(snapshots) == 0 {
		return 0, nil, false, err
	}
	for i := range snapshots {
		if err := ctx.Err(); err != nil {
			return 0, nil, false, err
		}
		s := &snapshots[i]
		s.digest = mailsignal.ComputeDigest(s.sender, s.snippet, s.headers, s.text, s.html)
	}
	n, err := writeDigestSnapshots(ctx, db, snapshots)
	if err != nil {
		return 0, nil, false, err
	}
	return n, &snapshots[len(snapshots)-1].key, n != len(snapshots), nil
}

func writeDigestSnapshots(ctx context.Context, db *sql.DB, snapshots []digestSnapshot) (int, error) {
	if len(snapshots) == 0 {
		return 0, nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	// 正文可能在计算期间已被改动并触发摘要失效。仅当原数据仍一致且没有更新摘要时回填。
	stmt, err := tx.PrepareContext(ctx, `INSERT OR REPLACE INTO message_chat_digest
		(message_id,is_automated,chat_preview,rich_layout,digest_ver)
		SELECT m.id,?,?,?,? FROM messages m WHERE m.id=?
		AND NOT EXISTS (SELECT 1 FROM message_chat_digest d WHERE d.message_id=m.id AND d.digest_ver>=?)
		AND m.sender_email=? AND m.snippet=? AND m.raw_headers=? AND m.body_text=? AND m.body_html_sanitized=?`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	var count int
	for _, s := range snapshots {
		res, err := stmt.ExecContext(ctx, s.digest.IsAutomated, s.digest.ChatPreview, s.digest.RichLayout, mailsignal.DigestVersion,
			s.id, mailsignal.DigestVersion, s.sender, s.snippet, s.headers, s.text, s.html)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		count += int(n)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return count, nil
}
