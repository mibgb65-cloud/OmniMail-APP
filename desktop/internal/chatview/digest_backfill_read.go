package chatview

import (
	"context"
	"database/sql"

	"omnimail/internal/mailsignal"
)

const digestBatchBytes = 8 << 20

type digestKey struct {
	receivedAt, sentAt int64
	id                 string
}

func digestCandidatesSQL(before *digestKey, limit int) (string, []any) {
	query := `SELECT r.id,r.received_at,r.sent_at FROM messages r INDEXED BY idx_msg_chat_recent
		LEFT JOIN message_chat_digest d ON d.message_id=r.id
		WHERE (d.message_id IS NULL OR d.digest_ver < ?)`
	args := []any{mailsignal.DigestVersion}
	if before != nil {
		// 前两列形成索引范围；用 ID 补足同时间戳组内的全序。
		query += ` AND (r.received_at,r.sent_at,r.id) < (?,?,?)`
		args = append(args, before.receivedAt, before.sentAt, before.id)
	}
	return query + ` ORDER BY r.received_at DESC,r.sent_at DESC,r.id DESC LIMIT ?`, append(args, limit)
}

func readDigestSnapshots(ctx context.Context, db *sql.DB, limit int, before *digestKey) ([]digestSnapshot, error) {
	candidates, args := digestCandidatesSQL(before, limit)
	// 先在 SQLite 内确定可装入预算的连续前缀，再将正文传给 Go。
	// 首封若已超预算则单独处理，既不截断摘要输入，也不永久跳过长邮件。
	query := `WITH candidates AS MATERIALIZED (` + candidates + `),
	sizes AS MATERIALIZED (
		SELECT c.id,c.received_at,c.sent_at,
			octet_length(m.sender_email)+octet_length(m.snippet)+octet_length(m.raw_headers)
			+octet_length(m.body_text)+octet_length(m.body_html_sanitized) AS bytes
		FROM candidates c CROSS JOIN messages m ON m.id=c.id
	),
	budget AS MATERIALIZED (
		SELECT *, SUM(bytes) OVER ordered AS used, ROW_NUMBER() OVER ordered AS position
		FROM sizes
		WINDOW ordered AS (ORDER BY received_at DESC,sent_at DESC,id DESC ROWS UNBOUNDED PRECEDING)
	)
	SELECT b.id,b.received_at,b.sent_at,m.sender_email,m.snippet,m.raw_headers,m.body_text,m.body_html_sanitized
	FROM budget b CROSS JOIN messages m ON m.id=b.id WHERE b.position=1 OR b.used<=?
	ORDER BY b.received_at DESC,b.sent_at DESC,b.id DESC`
	rows, err := db.QueryContext(ctx, query, append(args, digestBatchBytes)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []digestSnapshot
	for rows.Next() {
		var s digestSnapshot
		if err := rows.Scan(&s.id, &s.key.receivedAt, &s.key.sentAt,
			&s.sender, &s.snippet, &s.headers, &s.text, &s.html); err != nil {
			return nil, err
		}
		s.key.id = s.id
		out = append(out, s)
	}
	return out, rows.Err()
}
