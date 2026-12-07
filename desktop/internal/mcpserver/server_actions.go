package mcpserver

import (
	"fmt"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

func (m *Manager) GetStatus() ServerStatusDTO {
	sess, activeID, locked := m.profMgr.InspectActiveState()
	m.mu.Lock()
	running, boundPort, internalOnly, lastErr, lastErrCode := m.running, m.boundPort, m.internalOnly, m.lastErr, m.lastErrCode
	m.mu.Unlock()

	out := ServerStatusDTO{
		Port: config.DefaultMcpPort, ActiveProfileID: activeID, ProfileLocked: locked,
		LastError: lastErr, ErrorCode: lastErrCode,
	}
	if sess != nil {
		settings := config.LoadProfileSettings(sess.ProfileDir)
		out.Enabled, out.Paused = settings.McpEnabled, settings.McpPaused
		if settings.McpPort >= config.MinMcpPort && settings.McpPort <= config.MaxMcpPort {
			out.Port = settings.McpPort
		}
		out.ActiveProfileID, out.ActiveProfileName = sess.Meta.ID, sess.Meta.Name
		if sess.DB != nil {
			out.ActiveClientCount, out.TodayCallCount, out.PendingApprovalCnt, out.HardBlockedTodayCnt, out.GuardedTodayCnt = QueryDashboardCounts(sess.DB, time.Now())
		}
	}
	if running && boundPort > 0 && !internalOnly {
		out.Port = boundPort
	}
	out.Running = running && !internalOnly && out.Enabled && !out.Paused && !out.ProfileLocked
	out.EndpointURL = m.EndpointURL(out.Port)
	return out
}

func (m *Manager) ApproveSendRequest(sess *profilemgr.Session, approvalID string) (SendApprovalDTO, error) {
	apr, err := GetApprovalByID(sess.DB, approvalID)
	if err != nil {
		return SendApprovalDTO{}, err
	}
	if apr.State == ApprovalExpired {
		return apr, apperr.New(apperr.CodeMcpApprovalExpired, "该发信审批请求已超过 10 分钟有效期")
	}
	if apr.State != ApprovalPending {
		return apr, apperr.New(apperr.CodeInvalidInput, "该审批请求已处理（当前状态: "+apr.State+"）")
	}
	d, err := outbox.GetDraft(sess.DB, apr.DraftID)
	if err != nil {
		return SendApprovalDTO{}, err
	}
	mode, err := accounts.GetSendMode(sess.DB, d.AccountID)
	if err != nil {
		return SendApprovalDTO{}, err
	}
	if mode == accounts.SendReceiveOnly {
		return SendApprovalDTO{}, accounts.ReceiveOnlyError()
	}
	now := time.Now().UnixMilli()
	res, err := sess.DB.Exec(`UPDATE mcp_send_approvals SET state=?, resolved_at=? WHERE id=? AND state=? AND expires_at>?`,
		ApprovalApproved, now, apr.ID, ApprovalPending, now)
	if err != nil {
		return SendApprovalDTO{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		_, _ = ExpireOverdueApprovals(sess.DB, now)
		return SendApprovalDTO{}, apperr.New(apperr.CodeMcpApprovalExpired, "发信审批单已过期或已被处理")
	}
	job, err := m.scheduler.SendDraft(sess, outbox.SendDraftRequest{
		DraftID: d.ID, BypassUndoWindow: false, MinUndoSeconds: 10,
	})
	if err != nil {
		_, _ = sess.DB.Exec(`UPDATE mcp_send_approvals SET state=?, resolved_at=NULL WHERE id=?`, ApprovalPending, apr.ID)
		return SendApprovalDTO{}, err
	}
	_, _ = sess.DB.Exec(`UPDATE mcp_send_approvals SET outbox_job_id=? WHERE id=?`, job.ID, apr.ID)
	m.recordDesktopDecisionAudit(sess, apr, AuditAllowed, fmt.Sprintf("桌面批准发送 · %s → %s", truncatePreviewRunes(apr.Subject, 48), strings.Join(apr.To, ", ")))
	m.emitApprovalUpdated(apr.ID, apr.DraftID, ApprovalApproved, job.ID)
	m.emitStatusChanged()
	return GetApprovalByID(sess.DB, apr.ID)
}

func (m *Manager) OpenApprovalInCompose(sess *profilemgr.Session, approvalID string) (string, error) {
	apr, err := GetApprovalByID(sess.DB, approvalID)
	if err != nil {
		return "", err
	}
	if apr.State == ApprovalExpired {
		return "", apperr.New(apperr.CodeMcpApprovalExpired, "该发信审批请求已超过 10 分钟有效期")
	}
	if apr.State != ApprovalPending {
		return "", apperr.New(apperr.CodeInvalidInput, "该审批请求已处理")
	}
	if _, err := outbox.GetDraft(sess.DB, apr.DraftID); err != nil {
		return "", err
	}
	now := time.Now().UnixMilli()
	res, err := sess.DB.Exec(`UPDATE mcp_send_approvals SET state=?, resolved_at=? WHERE id=? AND state=?`,
		ApprovalOpenedInCompose, now, apr.ID, ApprovalPending)
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", apperr.New(apperr.CodeMcpApprovalExpired, "审批请求状态已变更")
	}
	m.recordDesktopDecisionAudit(sess, apr, AuditAllowed, "转入桌面写信窗人工微调 · "+truncatePreviewRunes(apr.Subject, 56))
	m.emitApprovalUpdated(apr.ID, apr.DraftID, ApprovalOpenedInCompose, "")
	m.emitStatusChanged()
	return apr.DraftID, nil
}

func (m *Manager) RejectSendRequest(sess *profilemgr.Session, approvalID string) error {
	apr, err := GetApprovalByID(sess.DB, approvalID)
	if err != nil || apr.State != ApprovalPending {
		return err
	}
	now := time.Now().UnixMilli()
	if _, err = sess.DB.Exec(`UPDATE mcp_send_approvals SET state=?, resolved_at=? WHERE id=? AND state=?`,
		ApprovalRejected, now, apr.ID, ApprovalPending); err != nil {
		return err
	}
	m.recordDesktopDecisionAudit(sess, apr, AuditDenied, "桌面拒绝发送并退回草稿 · "+truncatePreviewRunes(apr.Subject, 56))
	m.emitApprovalUpdated(apr.ID, apr.DraftID, ApprovalRejected, "")
	m.emitStatusChanged()
	return nil
}

func (m *Manager) recordAudit(gctx *GuardContext, toolName, summary, status, errCode, draftID, approvalID string) {
	if gctx == nil || gctx.Session == nil || gctx.Session.DB == nil {
		return
	}
	if logged, err := AppendAuditLog(gctx.Session.DB, AuditLogDTO{
		ClientID: gctx.Client.ID, ClientName: firstNonEmpty(gctx.EffectiveClientName, gctx.Client.Name), ToolName: toolName,
		TargetSummary: summary, Status: status, ErrorCode: errCode, DraftID: draftID, ApprovalID: approvalID,
	}); err == nil && m.bus != nil {
		m.bus.Emit(events.McpAuditAppended, events.McpAuditAppendedPayload{
			ID: logged.ID, ClientName: logged.ClientName, ToolName: logged.ToolName, TargetSummary: logged.TargetSummary,
			Status: logged.Status, ErrorCode: logged.ErrorCode, ApprovalID: logged.ApprovalID, CreatedAt: logged.CreatedAt,
		})
	}
}

func (m *Manager) recordDesktopDecisionAudit(sess *profilemgr.Session, apr SendApprovalDTO, status, summary string) {
	if logged, err := AppendAuditLog(sess.DB, AuditLogDTO{
		ClientID: apr.ClientID, ClientName: apr.ClientName, ToolName: "send_draft",
		TargetSummary: summary, Status: status, DraftID: apr.DraftID, ApprovalID: apr.ID,
	}); err == nil && m.bus != nil {
		m.bus.Emit(events.McpAuditAppended, events.McpAuditAppendedPayload{
			ID: logged.ID, ClientName: logged.ClientName, ToolName: logged.ToolName,
			TargetSummary: logged.TargetSummary, Status: logged.Status, ApprovalID: logged.ApprovalID, CreatedAt: logged.CreatedAt,
		})
	}
}

func (m *Manager) emitStatusChanged() {
	if m.bus == nil {
		return
	}
	st := m.GetStatus()
	m.bus.Emit(events.McpStatusChanged, events.McpStatusChangedPayload{
		Enabled: st.Enabled, Paused: st.Paused, Running: st.Running, Port: st.Port,
		EndpointURL: st.EndpointURL, LastError: st.LastError, ErrorCode: st.ErrorCode, PendingCount: st.PendingApprovalCnt,
	})
}

func (m *Manager) emitApprovalUpdated(approvalID, draftID, state, jobID string) {
	if m.bus != nil {
		m.bus.Emit(events.McpApprovalUpdated, events.McpApprovalUpdatedPayload{
			ApprovalID: approvalID, DraftID: draftID, State: state, OutboxJob: jobID,
		})
	}
}

func (m *Manager) wakeDesktopWindow() {
	m.mu.Lock()
	fn := m.wakeWindowFn
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (m *Manager) notifyApprovalRequest(clientName string) {
	m.mu.Lock()
	fn := m.notifyFn
	m.mu.Unlock()
	if fn != nil {
		name := firstNonEmpty(clientName, "外部 Agent")
		fn("OmniMail · 发信审批请求", fmt.Sprintf("来源 %s 请求发送邮件，请在桌面端核对并确认", name))
	}
}
