package mcpserver

import (
	"encoding/json"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/documentread"
	"omnimail/internal/mailproto"
)

func (m *Manager) toolGetMessage(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input struct {
		MailID string `json:"mailId"`
		Format string `json:"format"`
		documentread.PageRequest
	}
	if json.Unmarshal(raw, &input) != nil || input.MailID == "" || !validInputText(input.MailID, 128) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "缺少有效的邮件 ID")
	}
	if input.Format == "" {
		input.Format = "text"
	}
	if input.Format != "text" && input.Format != "html" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "正文格式仅支持 text 或 html")
	}
	_, allowed, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	var accountID, threadID, folder, subject, senderName, senderEmail, to, cc, bcc, body, html, headers, security, invite, otp string
	var received, sent int64
	var unread, starred bool
	err = gctx.Session.DB.QueryRowContext(gctx.context(), `SELECT account_id,thread_id,folder,subject,sender_name,sender_email,to_json,cc_json,bcc_json,
  body_text,body_html_sanitized,raw_headers,security_json,meeting_invite_json,otp_json,received_at,sent_at,is_unread,is_starred FROM messages WHERE id=?`, input.MailID).
		Scan(&accountID, &threadID, &folder, &subject, &senderName, &senderEmail, &to, &cc, &bcc, &body, &html, &headers, &security, &invite, &otp, &received, &sent, &unread, &starred)
	if err != nil {
		return toolOutcome{}, apperr.New(apperr.CodeNotFound, "找不到可读取的邮件")
	}
	if _, ok := allowed[accountID]; !ok {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "该邮件所属邮箱未授权")
	}
	classification := classifyReadableMessage(gctx, input.MailID)
	if classification.Tier == ai.SensitiveHard {
		return toolOutcome{}, apperr.New(apperr.CodeMcpSensitiveBlocked, classification.Reason)
	}
	redacted := classification.Tier == ai.SensitiveSoft && !gctx.Client.AllowOTPPlaintext
	if input.Format == "html" {
		body = html
	} else if strings.TrimSpace(body) == "" {
		body = mailproto.StripHTMLToText(html)
	}
	if redacted {
		body, subject, headers = ai.RedactOTPValues(body), ai.RedactOTPValues(subject), ai.RedactOTPValues(headers)
		otp = ""
	}
	page, err := documentread.TextPage(gctx.context(), body, input.PageRequest)
	if err != nil {
		return toolOutcome{}, apperr.Wrap(apperr.CodeInvalidInput, "邮件正文读取失败", err)
	}
	attachments, err := fullAttachmentMetadata(gctx, input.MailID)
	if err != nil {
		return toolOutcome{}, err
	}
	labels := []string{}
	rows, err := gctx.Session.DB.QueryContext(gctx.context(), `SELECT label_id FROM message_labels WHERE message_id=? ORDER BY label_id`, input.MailID)
	if err != nil {
		return toolOutcome{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return toolOutcome{}, err
		}
		labels = append(labels, id)
	}
	if err := rows.Err(); err != nil {
		return toolOutcome{}, err
	}
	data := map[string]any{
		"id": input.MailID, "accountId": accountID, "threadId": threadID, "folder": folder, "subject": subject,
		"senderName": senderName, "senderEmail": senderEmail, "recipients": decodeJSONField(to), "cc": decodeJSONField(cc), "bcc": decodeJSONField(bcc),
		"bodyText": page.Text, "bodyFormat": input.Format, "offset": page.Offset, "nextOffset": page.NextOffset, "hasMore": page.HasMore,
		"rawHeaders": headers, "security": decodeJSONField(security), "meetingInvite": decodeJSONField(invite), "otp": decodeJSONField(otp),
		"receivedAtMs": received, "sentAtMs": sent, "unread": unread, "starred": starred, "labels": labels, "attachments": attachments, "redacted": redacted,
	}
	state := AuditAllowed
	if redacted {
		state = AuditRedacted
	}
	return toolOutcome{Data: data, Summary: "读取完整邮件资料", AuditState: state}, nil
}

func decodeJSONField(raw string) any {
	var decoded any
	if json.Unmarshal([]byte(raw), &decoded) == nil {
		return decoded
	}
	return nil
}

func fullAttachmentMetadata(gctx *GuardContext, mailID string) ([]map[string]any, error) {
	rows, err := gctx.Session.DB.QueryContext(gctx.context(), `SELECT id,filename,mime_type,size_bytes,is_inline,content_id,status FROM attachments WHERE message_id=? ORDER BY rowid`, mailID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, name, mimeType, contentID, status string
		var size int64
		var inline bool
		if err := rows.Scan(&id, &name, &mimeType, &size, &inline, &contentID, &status); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{"id": id, "name": name, "mimeType": mimeType, "sizeBytes": size, "isInline": inline, "contentId": contentID, "status": status})
	}
	return items, rows.Err()
}
