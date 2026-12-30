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
		search.MailboxFilter
		View                                      string `json:"view"`
		Query, Keyword, AccountID, Folder, Cursor string
		Order                                     string `json:"order"`
		AccountIDSnake                            string `json:"account_id"`
		PageSize                                  int    `json:"pageSize"`
		PageSizeSnake                             int    `json:"page_size"`
		Limit                                     int    `json:"limit"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的邮件检索参数")
	}
	if in.Order != "" && in.Order != "asc" && in.Order != "desc" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "检索排序请使用 asc 或 desc")
	}
	if in.Cursor != "" && (in.Order == "asc") != strings.HasPrefix(in.Cursor, "asc:") {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "翻页时请保持原检索排序")
	}
	for _, field := range []struct {
		text string
		max  int
	}{{in.Query, 1024}, {in.Keyword, 1024}, {in.AccountID, 128}, {in.AccountIDSnake, 128}, {in.Folder, 64}, {in.Cursor, 256}} {
		if !validInputText(field.text, field.max) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的邮件检索参数")
		}
	}
	allowedList, allowedMap, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(allowedList) == 0 {
		return toolOutcome{Data: map[string]any{"items": []any{}, "nextCursor": "", "totalCount": 0}, Summary: "检索邮件（无可用授权邮箱）"}, nil
	}
	var accIDs []string
	if accID := firstNonEmpty(in.AccountID, in.AccountIDSnake); accID != "" {
		if _, ok := allowedMap[accID]; !ok {
			return toolOutcome{Summary: "检索了未授权的邮箱"}, apperr.New(apperr.CodeMcpForbidden, "该邮箱不在密钥允许范围内")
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
	if !allowAllMailFolders(gctx) && (folder == "spam" || folder == "trash" || parsedFolder == "spam" || parsedFolder == "trash") {
		return toolOutcome{Summary: "尝试检索垃圾邮件箱或回收站被拦截"}, apperr.New(apperr.CodeMcpSensitiveBlocked, "禁止检索垃圾邮件箱与回收站")
	}
	canReadBody := clientHasScope(gctx.Client, ScopeReadBody)
	q := search.MailSearchQuery{
		Ascending: in.Order == "asc",
		Keyword:   kw, AccountIDs: accIDs, Folder: folder, Cursor: in.Cursor, Limit: limit, MetadataOnly: !canReadBody, IncludeAllFolders: allowAllMailFolders(gctx),
	}
	var page search.MessageListPage
	if internalAgentRead(gctx) && gctx.InternalLease.EngineName == "omni" {
		q.MailboxFilter = &in.MailboxFilter
		if in.View == "subjects" {
			if in.PageSize == 0 {
				q.Limit = omniSubjectPageSize
			}
			return omniSubjectSearch(gctx, q)
		}
		page, err = search.ListLocalMailbox(gctx.context(), gctx.Session.DB, q)
	} else {
		page, err = search.ListMessages(gctx.Session.DB, q, true)
	}
	if err != nil {
		return toolOutcome{}, err
	}
	auditState, redactedCnt := AuditAllowed, 0
	items := make([]map[string]any, 0, len(page.Items))
	for _, it := range page.Items {
		cls := classifyReadableMessage(gctx, it.ID)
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
		summary += fmt.Sprintf("（%d 封摘要已隐藏验证码）", redactedCnt)
	}
	total := len(items)
	if internalAgentRead(gctx) {
		total = page.TotalCount
	}
	return toolOutcome{
		Data:    map[string]any{"items": items, "nextCursor": page.NextCursor, "totalCount": total},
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
