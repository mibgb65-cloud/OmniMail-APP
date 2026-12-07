package mcpserver

import (
	"encoding/json"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

type toolRoute struct {
	scope      string
	extraScope string
	fn         func(*GuardContext, json.RawMessage) (toolOutcome, error)
}

func (m *Manager) toolRoutes() map[string]toolRoute {
	return map[string]toolRoute{
		"list_accounts":           {scope: ScopeReadMeta, fn: m.toolListAccounts},
		"list_folders":            {scope: ScopeReadFolders, fn: m.toolListFolders},
		"search_messages":         {scope: ScopeReadMeta, fn: m.toolSearchMessages},
		"get_thread":              {scope: ScopeReadBody, fn: m.toolGetThread},
		"search_contacts":         {scope: ScopeReadContacts, fn: m.toolSearchContacts},
		"create_draft":            {scope: ScopeWriteDraft, fn: m.toolCreateDraft},
		"update_draft":            {scope: ScopeWriteDraft, fn: m.toolUpdateDraft},
		"list_drafts":             {scope: ScopeWriteDraft, fn: m.toolListDrafts},
		"get_draft":               {scope: ScopeWriteDraft, fn: m.toolGetDraft},
		"delete_draft":            {scope: ScopeWriteDraft, fn: m.toolDeleteDraft},
		"open_draft_in_app":       {scope: ScopeWriteDraft, fn: m.toolOpenDraftInApp},
		"send_draft":              {scope: ScopeSendMail, fn: m.toolSendDraft},
		"get_outbox_status":       {scope: ScopeSendMail, fn: m.toolGetOutboxStatus},
		"cancel_outbox_job":       {scope: ScopeSendMail, fn: m.toolCancelOutboxJob},
		"get_workspace_context":   {scope: ScopeUIControl, fn: m.toolGetWorkspaceContext},
		"ui_navigate":             {scope: ScopeUIControl, fn: m.toolUINavigate},
		"ui_open_compose_prefill": {scope: ScopeUIControl, extraScope: ScopeWriteDraft, fn: m.toolUIOpenComposePrefill},
		"ui_highlight_messages":   {scope: ScopeUIControl, fn: m.toolUIHighlightMessages},
		"list_calendar_events":    {scope: ScopeReadCalendar, fn: m.toolListCalendarEvents},
		"upsert_calendar_event":   {scope: ScopeWriteCalendar, fn: m.toolUpsertCalendarEvent},
	}
}

func canCallTool(client ClientKeyDTO, scope string) bool {
	return clientHasScope(client, scope) &&
		(scope != ScopeReadContacts || client.AllAccounts) &&
		(scope != ScopeSendMail || client.SendPolicy != SendPolicyDisabled)
}

func canCallRoute(client ClientKeyDTO, r toolRoute) bool {
	return canCallTool(client, r.scope) && (r.extraScope == "" || canCallTool(client, r.extraScope))
}

func (m *Manager) visibleTools(client ClientKeyDTO) []mcpToolSchema {
	routes := m.toolRoutes()
	tools := make([]mcpToolSchema, 0, len(routes))
	for _, tool := range buildToolCatalog() {
		if route, ok := routes[tool.Name]; ok && canCallRoute(client, route) {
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
	if r.extraScope != "" && !canCallTool(gctx.Client, r.extraScope) {
		m.recordAudit(gctx, toolName, "缺少所需权限范围 "+r.extraScope, AuditDenied, apperr.CodeMcpForbidden, "", "")
		return nil, apperr.New(apperr.CodeMcpForbidden, "该密钥未授权执行 "+toolName+"（需 "+r.extraScope+" 权限）")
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
	started := time.Now()
	if !canCallTool(gctx.Client, reqScope) {
		m.recordAudit(gctx, toolName, "缺少所需权限范围 "+reqScope, AuditDenied, apperr.CodeMcpForbidden, "", "")
		m.emitInternalToolTrace(gctx, toolName, "缺少权限 "+reqScope, AuditDenied, apperr.CodeMcpForbidden, "", "", started)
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
		summary := firstNonEmpty(out.Summary, "操作未完成")
		m.recordAudit(gctx, toolName, summary, state, code, out.DraftID, out.ApprovalID)
		m.emitInternalToolTrace(gctx, toolName, summary, state, code, out.DraftID, out.ApprovalID, started)
		return nil, err
	}
	state := firstNonEmpty(out.AuditState, AuditAllowed)
	m.recordAudit(gctx, toolName, out.Summary, state, "", out.DraftID, out.ApprovalID)
	m.emitInternalToolTrace(gctx, toolName, out.Summary, state, "", out.DraftID, out.ApprovalID, started)
	return out.Data, nil
}

func (m *Manager) emitInternalToolTrace(gctx *GuardContext, toolName, summary, status, errCode, draftID, approvalID string, started time.Time) {
	if m.bus == nil || gctx == nil || gctx.InternalLease == nil || gctx.Session == nil {
		return
	}
	m.bus.Emit(events.AgentToolTrace, events.AgentToolTracePayload{
		ProfileID:  gctx.Session.Meta.ID,
		SessionID:  gctx.InternalLease.AgentSessionID,
		TurnID:     gctx.InternalLease.AgentTurnID,
		Engine:     gctx.InternalLease.EngineName,
		ToolName:   toolName,
		Summary:    summary,
		Status:     status,
		DurationMs: max(1, time.Since(started).Milliseconds()),
		DraftID:    draftID,
		ApprovalID: approvalID,
		ErrorCode:  errCode,
		CreatedAt:  time.Now().UnixMilli(),
	})
}

func errorToolResult(err error) mcpToolCallResult {
	payload, _ := json.Marshal(map[string]string{"errorCode": apperr.CodeOf(err), "message": err.Error()})
	return mcpToolCallResult{Content: []mcpContentBlock{{Type: "text", Text: string(payload)}}, IsError: true}
}
