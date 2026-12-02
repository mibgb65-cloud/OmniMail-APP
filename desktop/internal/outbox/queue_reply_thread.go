package outbox

import (
	"database/sql"
	"encoding/json"
	"strings"
)

func resolveReplyThreadAndHeaders(
	db *sql.DB,
	accountID, draftID, fallbackThreadID string,
) (threadID, inReplyTo, referencesJSON string, standalone bool) {
	threadID = fallbackThreadID
	referencesJSON = "[]"
	standalone = true
	if db == nil || strings.TrimSpace(draftID) == "" {
		return
	}

	var replyToMailID string
	if err := db.QueryRow(`SELECT reply_to_mail_id FROM drafts WHERE id = ?`, strings.TrimSpace(draftID)).Scan(&replyToMailID); err != nil {
		return
	}
	replyToMailID = strings.TrimSpace(replyToMailID)
	if replyToMailID == "" {
		return
	}

	var parentAccID, parentThreadID, parentRFCID, parentRefsJSON string
	if err := db.QueryRow(`
		SELECT account_id, thread_id, rfc_message_id, references_json
		FROM messages WHERE id = ?
	`, replyToMailID).Scan(&parentAccID, &parentThreadID, &parentRFCID, &parentRefsJSON); err != nil {
		return
	}

	cleanRFC := strings.Trim(strings.TrimSpace(parentRFCID), "<>")
	if cleanRFC != "" {
		inReplyTo = cleanRFC
		var refs []string
		_ = json.Unmarshal([]byte(parentRefsJSON), &refs)
		hasRFC := false
		for i, r := range refs {
			refs[i] = strings.Trim(strings.TrimSpace(r), "<>")
			if strings.EqualFold(refs[i], cleanRFC) {
				hasRFC = true
			}
		}
		if !hasRFC {
			refs = append(refs, cleanRFC)
		}
		if b, err := json.Marshal(refs); err == nil {
			referencesJSON = string(b)
		}
	}

	if parentAccID == accountID && strings.TrimSpace(parentThreadID) != "" {
		var exists int
		if db.QueryRow(`SELECT 1 FROM threads WHERE id = ?`, parentThreadID).Scan(&exists) == nil && exists == 1 {
			threadID = parentThreadID
			standalone = false
		}
	}
	return
}

func touchReplyThreadStats(db *sql.DB, threadID, snippet string, nowMs int64) {
	if db == nil || strings.TrimSpace(threadID) == "" {
		return
	}
	_, _ = db.Exec(`
		UPDATE threads
		SET msg_count = msg_count + 1,
		    last_msg_at = CASE WHEN last_msg_at > ? THEN last_msg_at ELSE ? END,
		    snippet = ?
		WHERE id = ?
	`, nowMs, nowMs, snippet, threadID)
}
