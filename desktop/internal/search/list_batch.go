package search

import (
	"database/sql"
	"net/url"
	"strings"
	"time"

	"omnimail/internal/mailrepair"
)

// loadMessageListItems 批量查询一页邮件列表摘要（不加载 body_text / body_html_sanitized / raw_headers，消除 N+1 查询）。
func loadMessageListItems(db *sql.DB, ids []string, blockRemoteImages bool) ([]MailItemDTO, error) {
	if len(ids) == 0 {
		return []MailItemDTO{}, nil
	}
	mailrepair.EnsureLegacyMailRepaired(db)

	ph := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args[i] = id
	}
	inClause := strings.Join(ph, ",")

	rows, err := db.Query(`
		SELECT m.id, m.thread_id, m.account_id, COALESCE(a.short_tag, ''), COALESCE(a.provider, 'imap'),
		       m.folder, m.sender_name, m.sender_email, m.to_json, m.cc_json, m.bcc_json, m.subject, m.snippet,
		       m.received_at, m.is_unread, m.is_starred, m.has_attachments, m.has_remote_images, m.remote_images_allowed,
		       m.snooze_until, m.scheduled_at, m.outbox_error, m.security_json, m.meeting_invite_json, m.otp_json,
		       CASE WHEN m.ai_summarized != 0 THEN 1 ELSE EXISTS (
		           SELECT 1 FROM ai_insights i WHERE i.message_id = m.id AND
		           CASE WHEN json_valid(i.insight_json)
		               THEN json_type(i.insight_json, '$.summary') = 'text'
		                   AND TRIM(json_extract(i.insight_json, '$.summary'), char(9, 10, 13, 32)) != ''
		               ELSE 0 END
		       ) END
		FROM messages m
		LEFT JOIN accounts a ON a.id = m.account_id
		WHERE m.id IN (`+inClause+`)
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := make(map[string]MailItemDTO, len(ids))
	var attMsgIDs []any
	for rows.Next() {
		var m MailItemDTO
		var toJ, ccJ, bccJ, secJ, icsJ, otpJ string
		var unreadInt, starInt, hasAttInt, remImgInt, remAllowInt, aiSumInt int
		var snoozeMs, schedMs int64
		if err := rows.Scan(
			&m.ID, &m.ThreadID, &m.AccountID, &m.AccountTag, &m.Provider,
			&m.Folder, &m.SenderName, &m.SenderEmail, &toJ, &ccJ, &bccJ, &m.Subject, &m.Snippet,
			&m.ReceivedAtUnixMs, &unreadInt, &starInt, &hasAttInt, &remImgInt, &remAllowInt,
			&snoozeMs, &schedMs, &m.OutboxError, &secJ, &icsJ, &otpJ, &aiSumInt,
		); err != nil {
			return nil, err
		}
		m.Unread = unreadInt != 0
		m.Starred = starInt != 0
		m.HasRemoteImages = remImgInt != 0
		m.AiSummarized = aiSumInt != 0
		m.AvatarText = pickAvatarChar(m.SenderName, m.SenderEmail)
		m.AvatarTone = avatarTones[int(hashStr(m.SenderEmail))%len(avatarTones)]
		m.Recipients = formatAddrJSON(toJ)
		m.Cc = formatAddrJSON(ccJ)
		m.Bcc = formatAddrJSON(bccJ)
		m.TimeText, m.FullTimeText = formatMailTimes(m.ReceivedAtUnixMs)
		if snoozeMs > 0 {
			m.SnoozeUntil = time.UnixMilli(snoozeMs).Format("01-02 15:04")
		}
		if schedMs > 0 {
			m.ScheduledAt = time.UnixMilli(schedMs).Format("2006-01-02 15:04")
		}
		m.SecurityWarning = decodeSecurityWarning(secJ)
		m.Otp, m.MeetingInvite = decodeMailExtras(otpJ, icsJ)
		highRisk := m.SecurityWarning != nil && m.SecurityWarning.Level == "danger"
		m.RemoteImagesAllowed = (!blockRemoteImages || remAllowInt != 0) && !highRisk
		m.Labels = []string{}
		m.Attachments = []AttachmentDTO{}
		m.Messages = []ThreadMessageDTO{{
			ID: m.ID, SenderName: m.SenderName, SenderEmail: m.SenderEmail,
			Recipients: m.Recipients, Cc: m.Cc, Bcc: m.Bcc, TimeText: m.FullTimeText,
			BodyParagraphs: splitParagraphs(m.Snippet),
		}}
		if hasAttInt != 0 {
			attMsgIDs = append(attMsgIDs, m.ID)
		}
		byID[m.ID] = m
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = rows.Close()

	labelMap, err := batchQueryLabels(db, inClause, args)
	if err != nil {
		return nil, err
	}
	attMap, err := batchQueryAttachments(db, attMsgIDs)
	if err != nil {
		return nil, err
	}
	items := make([]MailItemDTO, 0, len(ids))
	for _, id := range ids {
		m, ok := byID[id]
		if !ok {
			continue
		}
		if lbs := labelMap[id]; len(lbs) > 0 {
			m.Labels = lbs
		}
		if atts := attMap[id]; len(atts) > 0 {
			m.Attachments = atts
		}
		items = append(items, m)
	}
	return items, nil
}

func batchQueryLabels(db *sql.DB, inClause string, args []any) (map[string][]string, error) {
	out := make(map[string][]string)
	rows, err := db.Query(`SELECT message_id, label_id FROM message_labels WHERE message_id IN (`+inClause+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var mid, lid string
		if err := rows.Scan(&mid, &lid); err != nil {
			return nil, err
		}
		out[mid] = append(out[mid], lid)
	}
	return out, rows.Err()
}

func batchQueryAttachments(db *sql.DB, msgIDs []any) (map[string][]AttachmentDTO, error) {
	out := make(map[string][]AttachmentDTO)
	if len(msgIDs) == 0 {
		return out, nil
	}
	ph := make([]string, len(msgIDs))
	for i := range msgIDs {
		ph[i] = "?"
	}
	rows, err := db.Query(`
		SELECT message_id, id, filename, ext, size_bytes, kind, status
		FROM attachments WHERE message_id IN (`+strings.Join(ph, ",")+`) AND is_inline = 0 ORDER BY rowid ASC
	`, msgIDs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var mid string
		var a AttachmentDTO
		if err := rows.Scan(&mid, &a.ID, &a.Name, &a.Ext, &a.SizeBytes, &a.Kind, &a.Status); err != nil {
			return nil, err
		}
		a.SizeText = formatBytesText(a.SizeBytes)
		if a.Status == "ready" {
			a.PreviewURL = "/omnimail-attachment/" + url.PathEscape(a.ID)
		}
		out[mid] = append(out[mid], a)
	}
	return out, rows.Err()
}
