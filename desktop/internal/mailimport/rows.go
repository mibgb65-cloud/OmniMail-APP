package mailimport

import (
	"database/sql"
	"strings"
)

func insertImportedRow(tx *sql.Tx, accountID, threadID, folder string, unreadInt int, item preparedMessage) error {
	hasAtt := 0
	if len(item.attNames) > 0 {
		hasAtt = 1
	}
	hasRemote := 0
	if item.hasRemoteImg {
		hasRemote = 1
	}
	_, err := tx.Exec(`
		INSERT INTO messages (
			id, account_id, thread_id, remote_mailbox_id, remote_uid, rfc_message_id, in_reply_to, references_json,
			folder, sender_name, sender_email, to_json, cc_json, bcc_json, subject, snippet, body_text, body_html_sanitized,
			raw_blob_sha256, raw_headers, sent_at, received_at, is_unread, is_starred, has_attachments,
			has_remote_images, security_json, meeting_invite_json, size_bytes, remote_msg_id, remote_blob_id, remote_thread_id
		) VALUES (?, ?, ?, '', 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', '', '')
	`,
		item.msgID, accountID, threadID, item.rfcClean, item.inReplyTo, item.refsJSON,
		folder, item.parsed.Sender.Name, item.parsed.Sender.Email, item.toJSON, item.ccJSON, item.bccJSON,
		item.parsed.Subject, item.snippet, item.parsed.BodyText, item.sanitized,
		item.rawSHA, item.parsed.RawHeaders, item.sentMs, item.recvMs, unreadInt, item.flags.starred, hasAtt,
		hasRemote, item.securityJSON, item.meetingJSON, item.sizeBytes,
	)
	return err
}

func insertImportedAux(tx *sql.Tx, item preparedMessage, labelIDs []string, nowMs int64) error {
	for _, ar := range item.attachments {
		if _, err := tx.Exec(`
			INSERT INTO attachments(id, message_id, part_id, filename, ext, mime_type, content_id, is_inline, size_bytes, kind, status, blob_sha256, local_path, preview_text, last_access_at, remote_blob_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '')
		`, ar.id, item.msgID, ar.partID, ar.fn, ar.ext, ar.mime, ar.cid, ar.inlineInt, ar.size, ar.kind, ar.status, ar.sha, ar.path, ar.prev, nowMs); err != nil {
			return err
		}
	}
	for _, lid := range labelIDs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO message_labels(message_id, label_id) VALUES (?, ?)`, item.msgID, lid); err != nil {
			return err
		}
	}
	return nil
}

// 合并写入一批搜索记录，避免逐封触发 FTS5 保存点刷盘。
func insertImportedSearch(tx *sql.Tx, items []preparedMessage) error {
	const chunk = 200
	for start := 0; start < len(items); start += chunk {
		part := items[start:min(start+chunk, len(items))]
		var query strings.Builder
		query.WriteString("WITH fts_rows(message_id, subject, sender_name, sender_email, body_text, attachment_names) AS (VALUES ")
		args := make([]any, 0, len(part)*6)
		for i, item := range part {
			if i > 0 {
				query.WriteByte(',')
			}
			query.WriteString("(?,?,?,?,?,?)")
			args = append(args, item.msgID, item.parsed.Subject, item.parsed.Sender.Name, item.parsed.Sender.Email, item.parsed.BodyText, strings.Join(item.attNames, " "))
		}
		query.WriteString(`) INSERT INTO messages_fts(message_id, subject, sender_name, sender_email, body_text, attachment_names) SELECT message_id, subject, sender_name, sender_email, body_text, attachment_names FROM fts_rows`)
		if _, err := tx.Exec(query.String(), args...); err != nil {
			return err
		}
	}
	return nil
}
