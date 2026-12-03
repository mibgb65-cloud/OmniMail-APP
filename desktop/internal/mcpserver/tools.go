package mcpserver

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
	"omnimail/internal/search"
)

func (m *Manager) executeToolCall(gctx *GuardContext, toolName string, rawArgs json.RawMessage) mcpToolCallResult {
	type route struct {
		scope string
		fn    func(*GuardContext, json.RawMessage) (toolOutcome, error)
	}
	routes := map[string]route{
		"list_accounts":     {ScopeReadMeta, m.toolListAccounts},
		"list_folders":      {ScopeReadMeta, m.toolListFolders},
		"search_messages":   {ScopeReadMeta, m.toolSearchMessages},
		"get_thread":        {ScopeReadBody, m.toolGetThread},
		"search_contacts":   {ScopeReadMeta, m.toolSearchContacts},
		"create_draft":      {ScopeWriteDraft, m.toolCreateDraft},
		"update_draft":      {ScopeWriteDraft, m.toolUpdateDraft},
		"list_drafts":       {ScopeWriteDraft, m.toolListDrafts},
		"get_draft":         {ScopeWriteDraft, m.toolGetDraft},
		"delete_draft":      {ScopeWriteDraft, m.toolDeleteDraft},
		"open_draft_in_app": {ScopeWriteDraft, m.toolOpenDraftInApp},
		"send_draft":        {ScopeSendMail, m.toolSendDraft},
		"get_outbox_status": {ScopeSendMail, m.toolGetOutboxStatus},
		"cancel_outbox_job": {ScopeSendMail, m.toolCancelOutboxJob},
	}
	r, ok := routes[toolName]
	if !ok {
		m.recordAudit(gctx, toolName, "调用未知工具", AuditDenied, apperr.CodeInvalidInput, "", "")
		return errorToolResult(apperr.New(apperr.CodeInvalidInput, "未知的 MCP 工具: "+toolName))
	}
	return m.runGuardedTool(gctx, toolName, r.scope, rawArgs, r.fn)
}

type toolOutcome struct {
	Data       any
	Summary    string
	AuditState string
	DraftID    string
	ApprovalID string
}

func (m *Manager) runGuardedTool(
	gctx *GuardContext, toolName, reqScope string, rawArgs json.RawMessage,
	fn func(*GuardContext, json.RawMessage) (toolOutcome, error),
) mcpToolCallResult {
	if !clientHasScope(gctx.Client, reqScope) {
		m.recordAudit(gctx, toolName, "缺少所需权限范围 "+reqScope, AuditDenied, apperr.CodeMcpForbidden, "", "")
		return errorToolResult(apperr.New(apperr.CodeMcpForbidden, "该密钥未授权执行 "+toolName+"（需 "+reqScope+" 权限）"))
	}
	out, err := fn(gctx, rawArgs)
	if err != nil {
		code := firstNonEmpty(apperr.CodeOf(err), apperr.CodeInternal)
		state := AuditError
		if code == apperr.CodeMcpSensitiveBlocked {
			state = AuditBlockedSensitive
		} else if code == apperr.CodeMcpForbidden || code == apperr.CodeMcpAttachmentBlocked ||
			code == apperr.CodeMcpRateLimited || code == apperr.CodeReceiveOnly {
			state = AuditDenied
		}
		m.recordAudit(gctx, toolName, firstNonEmpty(out.Summary, err.Error()), state, code, out.DraftID, out.ApprovalID)
		return errorToolResult(err)
	}
	m.recordAudit(gctx, toolName, out.Summary, firstNonEmpty(out.AuditState, AuditAllowed), "", out.DraftID, out.ApprovalID)
	rawJSON, _ := json.Marshal(out.Data)
	return mcpToolCallResult{Content: []mcpContentBlock{{Type: "text", Text: string(rawJSON)}}}
}

func errorToolResult(err error) mcpToolCallResult {
	payload, _ := json.Marshal(map[string]string{"errorCode": apperr.CodeOf(err), "message": err.Error()})
	return mcpToolCallResult{Content: []mcpContentBlock{{Type: "text", Text: string(payload)}}, IsError: true}
}

func resolveAllowedRegularAccounts(gctx *GuardContext) ([]accounts.EmailAccountDTO, map[string]accounts.EmailAccountDTO, error) {
	all, err := accounts.List(gctx.Session.DB, gctx.Session.Vault)
	if err != nil {
		return nil, nil, err
	}
	allowedMap := make(map[string]accounts.EmailAccountDTO)
	out := make([]accounts.EmailAccountDTO, 0, len(all))
	for _, a := range all {
		prov := strings.ToLower(strings.TrimSpace(a.Provider))
		if prov == "muse" || prov == "musemail" || strings.HasSuffix(strings.ToLower(a.Email), "@muse.ai") || !clientAllowsAccount(gctx.Client, a.ID) {
			continue
		}
		allowedMap[a.ID] = a
		out = append(out, a)
	}
	return out, allowedMap, nil
}

func (m *Manager) toolListAccounts(gctx *GuardContext, _ json.RawMessage) (toolOutcome, error) {
	list, _, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	type item struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		Provider    string `json:"provider"`
		SendMode    string `json:"sendMode"`
		CanSend     bool   `json:"canSend"`
	}
	items := make([]item, 0, len(list))
	for _, a := range list {
		items = append(items, item{
			ID: a.ID, Email: a.Email, DisplayName: a.Name, Provider: a.Provider,
			SendMode: string(a.SendMode), CanSend: a.SendMode != accounts.SendReceiveOnly,
		})
	}
	return toolOutcome{Data: map[string]any{"accounts": items}, Summary: fmt.Sprintf("读取允许邮箱列表（%d 个账号）", len(items))}, nil
}

func (m *Manager) toolListFolders(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		AccountID string `json:"accountId"`
	}
	_ = json.Unmarshal(raw, &in)
	list, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if accID := strings.TrimSpace(in.AccountID); accID != "" {
		acc, ok := allowedMap[accID]
		if !ok {
			return toolOutcome{Summary: "越权访问未授权邮箱目录"}, apperr.New(apperr.CodeMcpForbidden, "该邮箱不在密钥允许范围内")
		}
		fc, err := search.GetFolderCounts(gctx.Session.DB, accID)
		return toolOutcome{Data: fc, Summary: "读取目录计数 · " + acc.Email}, err
	}
	merged := search.FolderCounts{Counts: map[string]int{}, Totals: map[string]int{}, Labels: map[string]int{}}
	for _, a := range list {
		if fc, fErr := search.GetFolderCounts(gctx.Session.DB, a.ID); fErr == nil {
			for k, v := range fc.Counts {
				merged.Counts[k] += v
			}
			for k, v := range fc.Totals {
				merged.Totals[k] += v
			}
		}
	}
	return toolOutcome{Data: merged, Summary: "读取授权账号合并目录计数"}, nil
}

func (m *Manager) toolSearchContacts(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct{ Query, Keyword string }
	_ = json.Unmarshal(raw, &in)
	kw := firstNonEmpty(in.Query, in.Keyword)
	all, err := contacts.ListContacts(gctx.Session.DB, contacts.ContactQuery{Keyword: kw})
	if err != nil {
		return toolOutcome{}, err
	}
	if len(all) > 30 {
		all = all[:30]
	}
	items := make([]map[string]any, 0, len(all))
	for _, c := range all {
		items = append(items, map[string]any{
			"id": c.ID, "name": c.Name, "email": c.Email, "alternateEmails": c.AlternateEmails, "company": c.Company, "title": c.Title,
		})
	}
	summary := fmt.Sprintf("浏览通讯录 · 返回 %d 条", len(items))
	if kw != "" {
		summary = fmt.Sprintf("检索通讯录「%s」· 返回 %d 条", truncatePreviewRunes(ai.RedactOTPValues(kw), 36), len(items))
	}
	return toolOutcome{Data: map[string]any{"contacts": items}, Summary: summary}, nil
}

func classifyMessageByID(db *sql.DB, msgID string) ai.SensitiveClassification {
	var folder, subj, body, snippet, headers, secJ string
	var blocked int
	if db.QueryRow(`SELECT folder, subject, body_text, snippet, raw_headers, security_json, ai_blocked FROM messages WHERE id = ?`,
		msgID).Scan(&folder, &subj, &body, &snippet, &headers, &secJ, &blocked) != nil {
		return ai.SensitiveClassification{Tier: ai.SensitiveNone}
	}
	return ai.ClassifySensitiveMail(folder, subj, body, snippet, headers, secJ, blocked != 0)
}
