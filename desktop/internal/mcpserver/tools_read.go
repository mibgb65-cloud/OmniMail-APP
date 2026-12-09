package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/search"
)

func (m *Manager) toolSearchMessages(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		Query, Keyword, AccountID, Folder, Cursor string
		AccountIDSnake                            string `json:"account_id"`
		PageSize                                  int    `json:"pageSize"`
		PageSizeSnake                             int    `json:"page_size"`
		Limit                                     int    `json:"limit"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的邮件检索参数")
	}
	for _, field := range []struct {
		text string
		max  int
	}{{in.Query, 1024}, {in.Keyword, 1024}, {in.AccountID, 128}, {in.AccountIDSnake, 128}, {in.Folder, 64}, {in.Cursor, 256}} {
		if !validInputText(field.text, field.max) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的邮件检索参数")
		}
	}
	allowedList, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(allowedList) == 0 {
		return toolOutcome{Data: map[string]any{"items": []any{}, "nextCursor": "", "totalCount": 0}, Summary: "检索邮件（无可用授权邮箱）"}, nil
	}
	var accIDs []string
	if accID := firstNonEmpty(in.AccountID, in.AccountIDSnake); accID != "" {
		if _, ok := allowedMap[accID]; !ok {
			return toolOutcome{Summary: "越权检索未授权邮箱"}, apperr.New(apperr.CodeMcpForbidden, "该邮箱不在密钥允许范围内")
		}
		accIDs = []string{accID}
	} else {
		for _, a := range allowedList {
			accIDs = append(accIDs, a.ID)
		}
	}
	limit := max(in.PageSize, max(in.PageSizeSnake, in.Limit))
	if limit <= 0 || limit > 50 {
		limit = 50
	}
	folder := strings.ToLower(strings.TrimSpace(in.Folder))
	kw := firstNonEmpty(in.Query, in.Keyword)
	parsedFolder := search.ParseKeywordOperators(kw).Folder
	if folder == "spam" || folder == "trash" || parsedFolder == "spam" || parsedFolder == "trash" {
		return toolOutcome{Summary: "尝试检索垃圾箱/回收站被拦截"}, apperr.New(apperr.CodeMcpSensitiveBlocked, "禁止检索垃圾邮件箱与回收站")
	}
	canReadBody := clientHasScope(gctx.Client, ScopeReadBody)
	page, err := search.ListMessages(gctx.Session.DB, search.MailSearchQuery{
		Keyword: kw, AccountIDs: accIDs, Folder: folder, Cursor: in.Cursor, Limit: limit, MetadataOnly: !canReadBody,
	}, true)
	if err != nil {
		return toolOutcome{}, err
	}
	auditState, redactedCnt := AuditAllowed, 0
	items := make([]map[string]any, 0, len(page.Items))
	for _, it := range page.Items {
		cls := classifyMessageByID(gctx.Session.DB, it.ID)
		subj, snip, notice := it.Subject, it.Snippet, ""
		if cls.Tier == ai.SensitiveHard {
			subj, snip, notice = "[SENSITIVE_BLOCKED]", "[已按敏感守卫拦截摘要]", cls.Reason
		} else if cls.Tier == ai.SensitiveSoft && !gctx.Client.AllowOTPPlaintext {
			rSubj, rSnip := ai.RedactOTPValues(subj), ai.RedactOTPValues(snip)
			if rSubj != subj || rSnip != snip {
				auditState = AuditRedacted
				redactedCnt++
			}
			subj, snip = rSubj, rSnip
		}
		row := map[string]any{
			"id": it.ID, "threadId": it.ThreadID, "accountId": it.AccountID, "folder": it.Folder,
			"fromName": it.SenderName, "fromEmail": it.SenderEmail, "to": it.Recipients,
			"subject": subj, "receivedAt": it.ReceivedAtUnixMs,
			"unread": it.Unread, "starred": it.Starred, "hasAttachment": len(it.Attachments) > 0,
		}
		if canReadBody {
			row["snippet"] = snip
		}
		if notice != "" {
			row["guardNotice"] = notice
		}
		items = append(items, row)
	}
	summary := fmt.Sprintf("检索邮件 · 返回 %d 封", len(items))
	if redactedCnt > 0 {
		summary += fmt.Sprintf("（%d 封摘要已脱敏）", redactedCnt)
	}
	return toolOutcome{
		Data:    map[string]any{"items": items, "nextCursor": page.NextCursor, "totalCount": len(items)},
		Summary: summary, AuditState: auditState,
	}, nil
}

func (m *Manager) toolGetThread(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		ID, ThreadID, MailID string
		ThreadIDSnake        string `json:"thread_id"`
		MailIDSnake          string `json:"mail_id"`
	}
	if json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的会话读取参数")
	}
	targetID := firstNonEmpty(in.ID, in.ThreadID, in.MailID, in.ThreadIDSnake, in.MailIDSnake)
	if targetID == "" || !validInputText(targetID, 128) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "缺少有效的邮件或会话 ID")
	}
	allowed, _, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	allowedIDs := make([]string, 0, len(allowed))
	for _, a := range allowed {
		allowedIDs = append(allowedIDs, a.ID)
	}
	detail, err := search.GetScopedThreadDetail(gctx.Session.DB, targetID, allowedIDs)
	if err != nil {
		return toolOutcome{}, err
	}
	hardCount, redactCount := 0, 0
	var hardReason string
	outMsgs := make([]map[string]any, 0, len(detail.Messages))
	subj := detail.Subject

	for _, tm := range detail.Messages {
		cls := classifyMessageByID(gctx.Session.DB, tm.ID)
		plainBody := strings.Join(tm.BodyParagraphs, "\n\n")
		if cls.Tier == ai.SensitiveHard {
			hardCount++
			hardReason = cls.Reason
			row := map[string]any{
				"id": tm.ID, "senderName": tm.SenderName, "senderEmail": tm.SenderEmail,
				"recipients": tm.Recipients, "cc": tm.Cc, "timeText": tm.TimeText,
				"bodyText": "[SENSITIVE_BLOCKED] " + cls.Reason, "blocked": true,
			}
			if gctx.Client.Transport == TransportMCP {
				row["attachments"] = []mcpAttachmentMeta{}
			}
			outMsgs = append(outMsgs, row)
			continue
		}
		redacted := false
		if cls.Tier == ai.SensitiveSoft && !gctx.Client.AllowOTPPlaintext {
			plainBody, subj = ai.RedactOTPValues(plainBody), ai.RedactOTPValues(subj)
			redacted = true
			redactCount++
		}
		row := map[string]any{
			"id": tm.ID, "senderName": tm.SenderName, "senderEmail": tm.SenderEmail,
			"recipients": tm.Recipients, "cc": tm.Cc, "timeText": tm.TimeText,
			"bodyText": plainBody, "redacted": redacted,
		}
		if gctx.Client.Transport == TransportMCP {
			row["attachments"] = queryAttachmentMimeMeta(gctx.Session.DB, tm.ID)
		}
		outMsgs = append(outMsgs, row)
	}

	if len(outMsgs) > 0 && hardCount == len(outMsgs) {
		summary := firstNonEmpty(hardReason, "命中高危钓鱼/垃圾箱/私钥硬拦截规则") + " (" + apperr.CodeMcpSensitiveBlocked + ")"
		return toolOutcome{Summary: summary}, apperr.New(apperr.CodeMcpSensitiveBlocked, hardReason)
	}
	auditState, summary := AuditAllowed, "读取邮件会话"
	if hardCount > 0 {
		subj = "[SENSITIVE_BLOCKED]"
		auditState, summary = AuditBlockedSensitive, fmt.Sprintf("%s · 会话内 %d 封敏感邮件已硬拦截", summary, hardCount)
	} else if redactCount > 0 {
		auditState, summary = AuditRedacted, summary+" · 验证码自动替换为 [REDACTED_CODE]"
	}
	return toolOutcome{
		Data: map[string]any{
			"id": detail.ID, "threadId": detail.ThreadID, "accountId": detail.AccountID,
			"folder": detail.Folder, "subject": subj, "messages": outMsgs,
		},
		Summary: summary, AuditState: auditState,
	}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
