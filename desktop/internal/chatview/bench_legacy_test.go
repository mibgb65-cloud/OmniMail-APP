package chatview

import (
	"database/sql"
	"strings"

	"omnimail/internal/mailrepair"
	"omnimail/internal/mailsignal"
	"omnimail/internal/search"
)

const legacyBenchColumns = `m.id,m.account_id,m.thread_id,m.rfc_message_id,m.folder,
	m.sender_name,m.sender_email,m.to_json,m.cc_json,m.subject,m.snippet,m.body_text,m.body_html_sanitized,
	m.raw_headers,m.security_json,m.sent_at,m.received_at,m.is_unread,m.is_starred,m.has_attachments,
	m.has_remote_images,m.remote_images_allowed`

const legacyBenchPeerFilter = `AND m.id IN (SELECT message_id FROM message_participants WHERE peer_email=?)`

type legacyBenchMail struct {
	rawChatMsg
	rawHeaders string
}

func legacyBenchRowSQL(match string) string {
	return `SELECT ` + legacyBenchColumns + ` FROM messages m
		WHERE m.folder NOT IN ('drafts','trash','spam') AND (m.snooze_until=0 OR m.snooze_until<=?)
		` + match + ` ORDER BY m.received_at DESC,m.sent_at DESC,m.rowid DESC LIMIT 1500`
}

func legacyBenchRows(db *sql.DB, match string, args ...any) ([]legacyBenchMail, error) {
	rows, err := db.Query(legacyBenchRowSQL(match), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []legacyBenchMail
	for rows.Next() {
		var m legacyBenchMail
		if err := rows.Scan(&m.id, &m.accountID, &m.threadID, &m.rfcMsgID, &m.folder, &m.senderName,
			&m.senderEmail, &m.toJSON, &m.ccJSON, &m.subject, &m.snippet, &m.bodyText, &m.bodyHTML, &m.rawHeaders,
			&m.secJSON, &m.sentAt, &m.receivedAt, &m.unread, &m.starred, &m.hasAtt, &m.remImg, &m.remAllow); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return dedupLegacyBenchMail(out), rows.Err()
}

func dedupLegacyBenchMail(rows []legacyBenchMail) []legacyBenchMail {
	seen := make(map[string]int, len(rows))
	out := make([]legacyBenchMail, 0, len(rows))
	for _, m := range rows {
		rfc := strings.Trim(strings.TrimSpace(m.rfcMsgID), "<>")
		if rfc == "" {
			out = append(out, m)
			continue
		}
		key := m.accountID + "|" + strings.ToLower(rfc)
		if i, ok := seen[key]; ok {
			if out[i].folder == "archive" && m.folder != "archive" {
				m.unread, m.starred = max(m.unread, out[i].unread), max(m.starred, out[i].starred)
				out[i] = m
			} else {
				out[i].unread, out[i].starred = max(m.unread, out[i].unread), max(m.starred, out[i].starred)
			}
			continue
		}
		seen[key] = len(out)
		out = append(out, m)
	}
	return out
}

func legacyBenchIdentity(db *sql.DB) *identityIndex {
	mailrepair.EnsureLegacyMailRepaired(db)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS chat_peer_overrides (
		peer_key TEXT PRIMARY KEY, kind TEXT NOT NULL, updated_at INTEGER NOT NULL)`)
	return loadIdentityIndex(db)
}

func legacyBenchClassify(idx *identityIndex, m legacyBenchMail) msgClassification {
	m.autoSignal = mailsignal.IsAutomatedMailSignal(m.senderEmail, m.rawHeaders, m.bodyText, m.bodyHTML)
	return classifyMessage(idx, m.rawChatMsg)
}

func legacyBenchConversation(db *sql.DB, idx *identityIndex) ([]legacyBenchMail, error) {
	ids, err := db.Query(`SELECT DISTINCT message_id FROM message_participants WHERE peer_email IN (?)`, "active@example.test")
	if err != nil {
		return nil, err
	}
	defer ids.Close()
	args := []any{benchNow}
	for ids.Next() {
		var id string
		if err := ids.Scan(&id); err != nil {
			return nil, err
		}
		args = append(args, id)
	}
	if err := ids.Err(); err != nil {
		return nil, err
	}
	ids.Close()
	if len(args) == 1 {
		return nil, nil
	}
	rows, err := legacyBenchRows(db, `AND m.id IN (?`+strings.Repeat(",?", len(args)-2)+`)`, args...)
	if err != nil {
		return nil, err
	}
	var filtered []legacyBenchMail
	for _, m := range rows {
		if legacyBenchClassify(idx, m).kind != "group" {
			filtered = append(filtered, m)
		}
	}
	return filtered, nil
}

func legacyBenchUnread(db *sql.DB) (any, error) {
	rows, err := legacyBenchConversation(db, legacyBenchIdentity(db))
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, m := range rows {
		if m.unread != 0 {
			ids = append(ids, m.id)
		}
	}
	return ids, nil
}

func legacyBenchCounts(db *sql.DB) (any, error) {
	rows, err := db.Query(`SELECT folder,COUNT(1),SUM(CASE WHEN is_unread=1 THEN 1 ELSE 0 END)
		FROM messages GROUP BY folder`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := search.FolderCounts{Counts: make(map[string]int), Totals: make(map[string]int), Labels: make(map[string]int)}
	for rows.Next() {
		var folder string
		var total, unread int
		if err := rows.Scan(&folder, &total, &unread); err != nil {
			return nil, err
		}
		out.Totals[folder], out.Counts[folder] = total, unread
		switch folder {
		case "drafts", "outbox", "scheduled", "snoozed":
			out.Counts[folder] = total
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	var starred, drafts int
	if err := db.QueryRow(`SELECT COUNT(1) FROM messages WHERE is_starred=1 AND folder NOT IN ('trash','spam')`).Scan(&starred); err != nil {
		return nil, err
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM drafts`).Scan(&drafts); err != nil {
		return nil, err
	}
	out.Totals["starred"], out.Counts["starred"] = starred, starred
	if drafts > out.Counts["drafts"] {
		out.Counts["drafts"] = drafts
	}
	return out, nil
}
