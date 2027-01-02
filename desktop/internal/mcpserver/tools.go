package mcpserver

import (
	"encoding/json"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

func (m *Manager) visibleTools(client ClientKeyDTO) []mcpToolSchema {
	routes := m.toolRoutes()
	tools := make([]mcpToolSchema, 0, len(routes))
	for _, tool := range clientCatalog(client) {
		if route, ok := routes[tool.Name]; ok && canCallRoute(client, route) && !blockedInBackground(client, tool.Name) {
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
	var media []mcpContentBlock
	if rich, ok := data.(materialResult); ok {
		data, media = rich.Data, rich.Media
	}
	rawJSON, _ := json.Marshal(data)
	return mcpToolCallResult{Content: append([]mcpContentBlock{{Type: "text", Text: string(rawJSON)}}, media...)}
}

func (m *Manager) invokeTool(gctx *GuardContext, toolName string, rawArgs json.RawMessage) (any, error) {
	if blockedInBackground(gctx.Client, toolName) {
		m.recordAudit(gctx, toolName, "自动化不支持此操作", AuditDenied, apperr.CodeMcpForbidden, "", "")
		return nil, apperr.New(apperr.CodeMcpForbidden, "自动化不支持此操作")
	}
	r, ok := m.toolRoutes()[toolName]
	if !ok {
		m.recordAudit(gctx, "unknown_tool", "调用未知工具", AuditDenied, apperr.CodeInvalidInput, "", "")
		return nil, apperr.New(apperr.CodeInvalidInput, "未知的 MCP 工具")
	}
	if r.internalOnly && !internalAgentRead(gctx) {
		return nil, apperr.New(apperr.CodeMcpForbidden, "此工具由内置工作空间会话使用")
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
	var callID string
	if gctx.InternalLease != nil {
		callID = newSessionID()
	}
	if !canCallTool(gctx.Client, reqScope) {
		m.recordAudit(gctx, toolName, "缺少所需权限范围 "+reqScope, AuditDenied, apperr.CodeMcpForbidden, "", "")
		m.emitInternalToolTrace(gctx, callID, toolName, "缺少权限 "+reqScope, AuditDenied, apperr.CodeMcpForbidden, "", "", started)
		return nil, apperr.New(apperr.CodeMcpForbidden, "该密钥未授权执行 "+toolName+"（需 "+reqScope+" 权限）")
	}
	if err := gctx.context().Err(); err != nil {
		return nil, err
	}
	finishActivity := m.startAgentActivity(gctx, callID, toolName, rawArgs, started)
	m.emitInternalToolTrace(gctx, callID, toolName, "正在执行", "running", "", "", "", started)
	out, err := fn(gctx, rawArgs)
	// Omni 任务取消与业务提交可能同时发生，成功的回执仍要交给本机任务落盘。
	if err == nil && gctx.Client.automated && gctx.InternalLease != nil && out.DraftID != "" && (toolName == "update_draft" || toolName == "send_draft" && out.ApprovalID == "") {
		_, err = gctx.Session.DB.Exec(`INSERT OR IGNORE INTO automation_receipts(run_id,draft,approval) SELECT id,?,? FROM agent_automation_runs WHERE turn_id=? AND turn_id<>''`, out.DraftID, out.ApprovalID, gctx.InternalLease.AgentTurnID)
	}
	if err == nil && gctx.Client.automated && gctx.InternalLease != nil && out.DraftID != "" && m.bus != nil {
		m.bus.Emit(events.AgentAutomation, map[string]string{"profileId": gctx.Session.Meta.ID, "turnId": gctx.InternalLease.AgentTurnID, "status": "updated"})
	}
	if err == nil && (gctx.InternalLease == nil || gctx.InternalLease.EngineName != "omni") {
		err = gctx.context().Err()
	}
	if err != nil {
		code := firstNonEmpty(apperr.CodeOf(err), apperr.CodeInternal)
		finishActivity(nil, AuditError, code)
		state := AuditError
		if code == apperr.CodeMcpSensitiveBlocked {
			state = AuditBlockedSensitive
		} else if code == apperr.CodeMcpForbidden || code == apperr.CodeMcpAttachmentBlocked ||
			code == apperr.CodeMcpRateLimited || code == apperr.CodeReceiveOnly {
			state = AuditDenied
		}
		summary := firstNonEmpty(out.Summary, "操作未完成")
		m.recordAudit(gctx, toolName, summary, state, code, out.DraftID, out.ApprovalID)
		m.emitInternalToolTrace(gctx, callID, toolName, summary, state, code, out.DraftID, out.ApprovalID, started)
		return nil, err
	}
	state := firstNonEmpty(out.AuditState, AuditAllowed)
	finishActivity(out.Data, state, "")
	m.recordAudit(gctx, toolName, out.Summary, state, "", out.DraftID, out.ApprovalID)
	m.emitInternalToolTrace(gctx, callID, toolName, out.Summary, state, "", out.DraftID, out.ApprovalID, started)
	return out.Data, nil
}

func (m *Manager) emitInternalToolTrace(gctx *GuardContext, callID, toolName, summary, status, errCode, draftID, approvalID string, started time.Time) {
	if m.bus == nil || gctx == nil || gctx.InternalLease == nil || gctx.InternalLease.EngineName == "omni" || gctx.Session == nil {
		return
	}
	m.bus.Emit(events.AgentToolTrace, events.AgentToolTracePayload{
		CallID:     callID,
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
