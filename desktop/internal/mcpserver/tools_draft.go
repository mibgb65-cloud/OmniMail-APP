package mcpserver

import (
	"encoding/json"
	"html"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/outbox"
	"omnimail/internal/search"
)

func rejectAnyAttachmentArgument(raw json.RawMessage) error {
	var probe map[string]json.RawMessage
	if json.Unmarshal(raw, &probe) != nil {
		return nil
	}
	for _, key := range []string{"attachments", "attachmentPaths", "filePaths", "filePath", "files"} {
		if v, ok := probe[key]; ok {
			s := strings.TrimSpace(string(v))
			if s != "" && s != "null" && s != "[]" && s != `""` {
				return apperr.New(apperr.CodeMcpAttachmentBlocked, "V1 禁止外部 Agent 通过本地路径挂载附件，请在桌面写信窗手动添加")
			}
		}
	}
	return nil
}

func plainTextToSafeHTML(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	normalized := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var b strings.Builder
	for _, blk := range strings.Split(normalized, "\n\n") {
		b.WriteString("<p>")
		b.WriteString(strings.ReplaceAll(html.EscapeString(blk), "\n", "<br/>"))
		b.WriteString("</p>")
	}
	return b.String()
}

func (m *Manager) emitDraftMailDelta(gctx *GuardContext, accountID string) {
	if m.bus != nil && gctx != nil && gctx.Session != nil {
		counts, _ := search.GetFolderCounts(gctx.Session.DB, "")
		m.bus.Emit(events.MailDelta, events.MailDeltaPayload{AccountID: accountID, FolderCounts: counts.Counts})
	}
}

func (m *Manager) toolCreateDraft(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	if err := rejectAnyAttachmentArgument(raw); err != nil {
		return toolOutcome{Summary: "拒绝挂载任意本地路径附件"}, err
	}
	var in struct {
		Mode, AccountID, ReplyToMailID, Subject, Body string
		To, Cc, Bcc                                   []string
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "解析草稿参数失败")
	}
	allowedList, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(allowedList) == 0 {
		return toolOutcome{Summary: "无可用授权邮箱"}, apperr.New(apperr.CodeMcpForbidden, "当前密钥没有可用的发件邮箱权限")
	}
	mode := firstNonEmpty(strings.ToLower(in.Mode), "new")
	replyID := strings.TrimSpace(in.ReplyToMailID)
	reqAccID := strings.TrimSpace(in.AccountID)
	if reqAccID != "" {
		if _, ok := allowedMap[reqAccID]; !ok {
			return toolOutcome{Summary: "越权使用未授权发件账号"}, apperr.New(apperr.CodeMcpForbidden, "指定的发件账号不在密钥允许范围内")
		}
	} else if mode == "new" {
		reqAccID = allowedList[0].ID
	}
	switch mode {
	case "new":
		replyID = ""
	case "reply", "reply-all", "forward":
		if err := checkDraftQuote(gctx, allowedMap, replyID); err != nil {
			return toolOutcome{}, err
		}
	default:
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的草稿类型")
	}

	settings := config.LoadProfileSettings(gctx.Session.ProfileDir)
	created, err := outbox.CreateDraft(gctx.Session.DB, settings, outbox.CreateDraftRequest{
		Mode: mode, AccountID: reqAccID, ReplyToMailID: replyID,
		PrefillTo: in.To, Subject: in.Subject, Body: in.Body,
	})
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[created.AccountID]; !ok {
		_ = outbox.DeleteDraft(gctx.Session.DB, created.ID)
		return toolOutcome{Summary: "原邮件所属账号不在密钥白名单内"}, apperr.New(apperr.CodeMcpForbidden, "原邮件所属发件账号不在该密钥允许范围内")
	}

	needSave := false
	if len(in.To) > 0 {
		created.To, needSave = in.To, true
	}
	if len(in.Cc) > 0 {
		created.Cc, needSave = in.Cc, true
	}
	if len(in.Bcc) > 0 {
		created.Bcc, needSave = in.Bcc, true
	}
	if strings.TrimSpace(in.Subject) != "" {
		created.Subject, needSave = in.Subject, true
	}
	if strings.TrimSpace(in.Body) != "" {
		if (mode == "reply" || mode == "reply-all") && !strings.Contains(created.Body, in.Body) {
			created.Body = in.Body + created.Body
		}
		needSave = true
	}
	created.BodyHTML = plainTextToSafeHTML(created.Body)
	if needSave || created.BodyHTML != "" {
		if created, err = outbox.SaveDraft(gctx.Session.DB, created); err != nil {
			return toolOutcome{}, err
		}
	}
	m.emitDraftMailDelta(gctx, created.AccountID)
	return toolOutcome{
		Data: created, Summary: "创建草稿", DraftID: created.ID,
	}, nil
}

func (m *Manager) toolUpdateDraft(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	if err := rejectAnyAttachmentArgument(raw); err != nil {
		return toolOutcome{Summary: "拒绝挂载任意本地路径附件"}, err
	}
	var in struct {
		DraftID            string
		AccountID, Subject *string
		Body               *string
		To, Cc, Bcc        *[]string
	}
	if err := json.Unmarshal(raw, &in); err != nil || strings.TrimSpace(in.DraftID) == "" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "缺少有效的 draftId")
	}
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	cur, err := outbox.GetDraft(gctx.Session.DB, in.DraftID)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[cur.AccountID]; !ok {
		return toolOutcome{Summary: "越权修改未授权账号草稿"}, apperr.New(apperr.CodeMcpForbidden, "该草稿所属账号不在允许范围内")
	}
	if in.AccountID != nil && strings.TrimSpace(*in.AccountID) != "" {
		nextAcc := strings.TrimSpace(*in.AccountID)
		if _, ok := allowedMap[nextAcc]; !ok {
			return toolOutcome{Summary: "越权切换至未授权账号"}, apperr.New(apperr.CodeMcpForbidden, "目标发件账号不在允许范围内")
		}
		cur.AccountID = nextAcc
	}
	if in.To != nil {
		cur.To = *in.To
	}
	if in.Cc != nil {
		cur.Cc = *in.Cc
	}
	if in.Bcc != nil {
		cur.Bcc = *in.Bcc
	}
	if in.Subject != nil {
		cur.Subject = *in.Subject
	}
	if in.Body != nil {
		cur.Body = *in.Body
		cur.BodyHTML = plainTextToSafeHTML(cur.Body)
	}
	saved, err := outbox.SaveDraft(gctx.Session.DB, cur)
	if err != nil {
		return toolOutcome{}, err
	}
	m.emitDraftMailDelta(gctx, saved.AccountID)
	return toolOutcome{Data: saved, Summary: "更新草稿", DraftID: saved.ID}, nil
}
