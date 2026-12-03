package mcpserver

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/search"
)

type toolRoute struct {
	scope string
	fn    func(*GuardContext, json.RawMessage) (toolOutcome, error)
}

func (m *Manager) toolRoutes() map[string]toolRoute {
	return map[string]toolRoute{
		"list_accounts":     {ScopeReadMeta, m.toolListAccounts},
		"list_folders":      {ScopeReadFolders, m.toolListFolders},
		"search_messages":   {ScopeReadMeta, m.toolSearchMessages},
		"get_thread":        {ScopeReadBody, m.toolGetThread},
		"search_contacts":   {ScopeReadContacts, m.toolSearchContacts},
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
}

func canCallTool(client ClientKeyDTO, scope string) bool {
	return clientHasScope(client, scope) &&
		(scope != ScopeReadContacts || client.AllAccounts) &&
		(scope != ScopeSendMail || client.SendPolicy != SendPolicyDisabled)
}

func (m *Manager) visibleTools(client ClientKeyDTO) []mcpToolSchema {
	routes := m.toolRoutes()
	tools := make([]mcpToolSchema, 0, len(routes))
	for _, tool := range buildToolCatalog() {
		if route, ok := routes[tool.Name]; ok && canCallTool(client, route.scope) {
			tools = append(tools, tool)
		}
	}
	return tools
}

func (m *Manager) executeToolCall(gctx *GuardContext, toolName string, rawArgs json.RawMessage) mcpToolCallResult {
	data, err := m.invokeTool(gctx, toolName, rawArgs)
	if err != nil {
		return errorToolResult(err)
	}
	rawJSON, _ := json.Marshal(data)
	return mcpToolCallResult{Content: []mcpContentBlock{{Type: "text", Text: string(rawJSON)}}}
}

func (m *Manager) invokeTool(gctx *GuardContext, toolName string, rawArgs json.RawMessage) (any, error) {
	r, ok := m.toolRoutes()[toolName]
	if !ok {
		m.recordAudit(gctx, "unknown_tool", "调用未知工具", AuditDenied, apperr.CodeInvalidInput, "", "")
		return nil, apperr.New(apperr.CodeInvalidInput, "未知的 MCP 工具")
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
) (any, error) {
	if !canCallTool(gctx.Client, reqScope) {
		m.recordAudit(gctx, toolName, "缺少所需权限范围 "+reqScope, AuditDenied, apperr.CodeMcpForbidden, "", "")
		return nil, apperr.New(apperr.CodeMcpForbidden, "该密钥未授权执行 "+toolName+"（需 "+reqScope+" 权限）")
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
		m.recordAudit(gctx, toolName, firstNonEmpty(out.Summary, "操作未完成"), state, code, out.DraftID, out.ApprovalID)
		return nil, err
	}
	m.recordAudit(gctx, toolName, out.Summary, firstNonEmpty(out.AuditState, AuditAllowed), "", out.DraftID, out.ApprovalID)
	return out.Data, nil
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
		if !isRegularMailAccount(a.Provider, a.Email) || !clientAllowsAccount(gctx.Client, a.ID) {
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
			SendMode: string(a.SendMode), CanSend: a.SendMode != accounts.SendReceiveOnly && canCallTool(gctx.Client, ScopeSendMail),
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
		_, ok := allowedMap[accID]
		if !ok {
			return toolOutcome{Summary: "越权访问未授权邮箱目录"}, apperr.New(apperr.CodeMcpForbidden, "该邮箱不在密钥允许范围内")
		}
		fc, err := search.GetFolderCounts(gctx.Session.DB, accID)
		return toolOutcome{Data: fc, Summary: "读取指定邮箱目录计数"}, err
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

func classifyMessageByID(db *sql.DB, msgID string) ai.SensitiveClassification {
	var folder, subj, body, snippet, headers, secJ string
	var blocked int
	if db.QueryRow(`SELECT folder, subject, body_text, snippet, raw_headers, security_json, ai_blocked FROM messages WHERE id = ?`,
		msgID).Scan(&folder, &subj, &body, &snippet, &headers, &secJ, &blocked) != nil {
		return ai.SensitiveClassification{Tier: ai.SensitiveHard, Reason: "无法确认邮件的敏感状态"}
	}
	return ai.ClassifySensitiveMail(folder, subj, body, snippet, headers, secJ, blocked != 0)
}
