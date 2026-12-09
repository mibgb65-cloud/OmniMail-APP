package chatview

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

const candidateLimit = 1500

func jsonValues(ids []string) string {
	data, _ := json.Marshal(ids)
	return string(data)
}

func validateChatFilterIDs(ids []string) error {
	if len(ids) > 4096 {
		return apperr.New(apperr.CodeInvalidInput, "对话筛选项过多")
	}
	for _, id := range ids {
		if len(id) > 512 || strings.ContainsRune(id, 0) {
			return apperr.New(apperr.CodeInvalidInput, "无效的对话筛选标识")
		}
	}
	return nil
}

func appendAccountFilter(where string, args []any, ids []string) (string, []any) {
	if len(ids) == 0 {
		return where, args
	}
	return where + ` AND m.account_id IN (SELECT value FROM json_each(?))`, append(args, jsonValues(ids))
}

func candidateSQL(accountIDs []string, folder string, labelIDs []string) (string, []any) {
	where := `m.folder <> 'drafts'`
	var args []any
	switch f := strings.TrimSpace(folder); f {
	case "trash", "spam", "snoozed":
		where += ` AND m.folder = ?`
		args = append(args, f)
	case "starred":
		where += ` AND m.is_starred = 1 AND m.folder NOT IN ('trash','spam')`
	default:
		where += ` AND m.folder NOT IN ('trash','spam') AND (m.snooze_until = 0 OR m.snooze_until <= ?)`
		args = append(args, time.Now().UnixMilli())
	}
	where, args = appendAccountFilter(where, args, cleanAccountIDFilter(accountIDs))
	if len(labelIDs) > 0 {
		where += ` AND EXISTS (SELECT 1 FROM message_labels ml WHERE ml.message_id = m.id
			AND ml.label_id IN (SELECT value FROM json_each(?)))`
		args = append(args, jsonValues(labelIDs))
	}
	return `SELECT m.id,m.account_id,m.folder,m.sent_at,m.received_at,m.is_unread,m.is_starred,m.has_attachments
		FROM messages m INDEXED BY idx_msg_chat_recent WHERE ` + where +
		// 显式保留旧列表的并列顺序；覆盖索引仅需在同一时间戳组内排序。
		` ORDER BY m.received_at DESC,m.sent_at DESC,m.rowid DESC LIMIT ?`, append(args, candidateLimit)
}

const chatHeaderColumns = `m.id,m.thread_id,m.rfc_message_id,m.sender_name,m.sender_email,m.to_json,m.cc_json,m.subject,m.snippet`
const chatDigestColumns = `COALESCE(d.is_automated,0),COALESCE(d.chat_preview,''),COALESCE(d.rich_layout,0),COALESCE(d.digest_ver,0)`

func headerDest(m *rawChatMsg) []any {
	return []any{&m.id, &m.threadID, &m.rfcMsgID, &m.senderName, &m.senderEmail, &m.toJSON, &m.ccJSON, &m.subject, &m.snippet,
		&m.autoSignal, &m.preview, &m.richLayout, &m.digestVer}
}

func queryCandidateMessages(db *sql.DB, accountIDs []string, folder string, labelIDs []string) ([]rawChatMsg, error) {
	if err := validateChatFilterIDs(accountIDs); err != nil {
		return nil, err
	}
	if err := validateChatFilterIDs(labelIDs); err != nil {
		return nil, err
	}
	query, args := candidateSQL(accountIDs, folder, labelIDs)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	candidates := make([]rawChatMsg, 0, 64)
	for rows.Next() {
		var m rawChatMsg
		if err := rows.Scan(&m.id, &m.accountID, &m.folder, &m.sentAt, &m.receivedAt, &m.unread, &m.starred, &m.hasAtt); err != nil {
			return nil, err
		}
		candidates = append(candidates, m)
	}
	if err := rows.Err(); err != nil || len(candidates) == 0 {
		return candidates, err
	}
	rows.Close()
	ids := make([]string, len(candidates))
	index := make(map[string]int, len(candidates))
	for i, m := range candidates {
		ids[i], index[m.id] = m.id, i
	}
	h, err := db.Query(`SELECT `+chatHeaderColumns+`,`+chatDigestColumns+`
		FROM json_each(?) j CROSS JOIN messages m ON m.id=j.value
		LEFT JOIN message_chat_digest d ON d.message_id=m.id`, jsonValues(ids))
	if err != nil {
		return nil, err
	}
	defer h.Close()
	found := make([]bool, len(ids))
	for h.Next() {
		var m rawChatMsg
		if err := h.Scan(headerDest(&m)...); err != nil {
			return nil, err
		}
		i := index[m.id]
		status := candidates[i]
		m.accountID, m.folder, m.sentAt, m.receivedAt = status.accountID, status.folder, status.sentAt, status.receivedAt
		m.unread, m.starred, m.hasAtt = status.unread, status.starred, status.hasAtt
		candidates[i], found[i] = m, true
	}
	if err := h.Err(); err != nil {
		return nil, err
	}
	h.Close()
	out := candidates[:0]
	for i, m := range candidates {
		if found[i] {
			out = append(out, m)
		}
	}
	out = dedupChatMessages(out)
	return out, resolveMissingSignals(db, out)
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
		if prev, exists := seenRFC[key]; exists {
			if out[prev].folder == "archive" && r.folder != "archive" {
				r.unread, r.starred = max(r.unread, out[prev].unread), max(r.starred, out[prev].starred)
				out[prev] = r
			} else {
				out[prev].unread = max(out[prev].unread, r.unread)
				out[prev].starred = max(out[prev].starred, r.starred)
			}
			continue
		}
		seenRFC[key] = len(out)
		out = append(out, r)
	}
	return out
}
