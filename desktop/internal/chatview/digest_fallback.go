package chatview

import (
	"database/sql"

	"omnimail/internal/mailsignal"
)

func (m rawChatMsg) hasCurrentDigest() bool { return m.digestVer >= mailsignal.DigestVersion }

func resolveMissingSignals(db *sql.DB, msgs []rawChatMsg) error {
	var ids []string
	index := make(map[string]int)
	for i := range msgs {
		m := &msgs[i]
		if m.hasCurrentDigest() {
			continue
		}
		if mailsignal.IsAutomatedMailSignal(m.senderEmail, "", "", "") {
			m.autoSignal = true
			continue
		}
		m.autoSignal = false
		ids = append(ids, m.id)
		index[m.id] = i
	}
	if len(ids) == 0 {
		return nil
	}
	// 负数 substr 以字节裁尾，与 mailsignal 的窗口一致；只将必要尾部传回 Go。
	rows, err := db.Query(`SELECT m.id,m.raw_headers,
		COALESCE(substr(CAST(m.body_text AS BLOB),-6000),''),COALESCE(substr(CAST(m.body_html_sanitized AS BLOB),-12000),'')
		FROM json_each(?) j CROSS JOIN messages m ON m.id=j.value`, jsonValues(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, headers, text, html string
		if err := rows.Scan(&id, &headers, &text, &html); err != nil {
			return err
		}
		m := &msgs[index[id]]
		m.autoSignal = mailsignal.IsAutomatedMailSignal(m.senderEmail, headers, text, html)
	}
	return rows.Err()
}

func loadMissingPreviews(db *sql.DB, ids []string) (map[string]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := db.Query(`SELECT m.id,m.snippet,m.body_text,m.body_html_sanitized
		FROM json_each(?) j CROSS JOIN messages m ON m.id=j.value`, jsonValues(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string, len(ids))
	for rows.Next() {
		var id, snippet, text, html string
		if err := rows.Scan(&id, &snippet, &text, &html); err != nil {
			return nil, err
		}
		out[id] = mailsignal.ComputeChatPreview(snippet, text, html)
	}
	return out, rows.Err()
}
