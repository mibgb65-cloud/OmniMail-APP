package chatview

import (
	"database/sql"
	"strings"
	"time"
)

func queryCandidateMessages(db *sql.DB, accountIDs []string, folder string, labelIDs []string, onlyMsgIDs []string) ([]rawChatMsg, error) {
	where := []string{"m.folder <> 'drafts'"}
	var args []any

	f := strings.TrimSpace(folder)
	switch f {
	case "trash", "spam", "snoozed":
		where = append(where, "m.folder = ?")
		args = append(args, f)
	case "starred":
		where = append(where, "m.is_starred = 1 AND m.folder NOT IN ('trash','spam')")
	default:
		where = append(where, "m.folder NOT IN ('trash','spam')")
		where = append(where, "(m.snooze_until = 0 OR m.snooze_until <= ?)")
		args = append(args, time.Now().UnixMilli())
	}

	if len(accountIDs) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(accountIDs)), ",")
		where = append(where, "m.account_id IN ("+ph+")")
		for _, id := range accountIDs {
			args = append(args, id)
		}
	}
	if len(labelIDs) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(labelIDs)), ",")
		where = append(where, "EXISTS (SELECT 1 FROM message_labels ml WHERE ml.message_id = m.id AND ml.label_id IN ("+ph+"))")
		for _, lid := range labelIDs {
			args = append(args, lid)
		}
	}
	if len(onlyMsgIDs) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(onlyMsgIDs)), ",")
		where = append(where, "m.id IN ("+ph+")")
		for _, mid := range onlyMsgIDs {
			args = append(args, mid)
		}
	}

	rows, err := db.Query(`
		SELECT m.id, m.account_id, m.thread_id, m.rfc_message_id, m.folder,
		       m.sender_name, m.sender_email, m.to_json, m.cc_json,
		       m.subject, m.snippet, m.body_text, m.body_html_sanitized, m.raw_headers, m.security_json,
		       m.sent_at, m.received_at, m.is_unread, m.is_starred, m.has_attachments,
		       m.has_remote_images, m.remote_images_allowed
		FROM messages m
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY m.received_at DESC, m.sent_at DESC, m.rowid DESC
		LIMIT 1500
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []rawChatMsg
	for rows.Next() {
		var r rawChatMsg
		if rows.Scan(
			&r.id, &r.accountID, &r.threadID, &r.rfcMsgID, &r.folder,
			&r.senderName, &r.senderEmail, &r.toJSON, &r.ccJSON,
			&r.subject, &r.snippet, &r.bodyText, &r.bodyHTML, &r.rawHeaders, &r.secJSON,
			&r.sentAt, &r.receivedAt, &r.unread, &r.starred, &r.hasAtt, &r.remImg, &r.remAllow,
		) == nil {
			out = append(out, r)
		}
	}
	return dedupChatMessages(out), rows.Err()
}

func dedupChatMessages(rows []rawChatMsg) []rawChatMsg {
	seenRFC := make(map[string]int, len(rows))
	out := make([]rawChatMsg, 0, len(rows))
	for _, r := range rows {
		rfc := strings.Trim(strings.TrimSpace(r.rfcMsgID), "<>")
		if rfc == "" {
			out = append(out, r)
			continue
		}
		key := r.accountID + "|" + strings.ToLower(rfc)
		if prevIdx, exists := seenRFC[key]; exists {
			if out[prevIdx].folder == "archive" && r.folder != "archive" {
				r.unread = max(r.unread, out[prevIdx].unread)
				r.starred = max(r.starred, out[prevIdx].starred)
				out[prevIdx] = r
			} else {
				out[prevIdx].unread = max(out[prevIdx].unread, r.unread)
				out[prevIdx].starred = max(out[prevIdx].starred, r.starred)
			}
			continue
		}
		seenRFC[key] = len(out)
		out = append(out, r)
	}
	return out
}
