package mcpserver

import (
	"database/sql"
	"fmt"
	"slices"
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
		return apr, apperr.New(apperr.CodeMcpApprovalExpired, "该发件审批请求已超过 10 分钟有效期")
	}
	if apr.State != ApprovalPending {
		return apr, apperr.New(apperr.CodeInvalidInput, "该审批请求已处理（当前状态："+approvalStateLabel(apr.State)+"）")
	}
	if apr.ClientID == internalClientPrefix+"omni" {
		return m.approveOmni(sess, apr)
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
	var version string
	err = sess.DB.QueryRow(`SELECT version FROM mcp_approval_versions WHERE approval_id=?`, apr.ID).Scan(&version)
	if err == sql.ErrNoRows {
		// 旧客户端只留存正文预览。仅接受未再编辑且能从预览完整核对的纯文本草稿。
		if d.UpdatedAtUnixMs <= apr.CreatedAt && d.AccountID == apr.AccountID && d.Subject == apr.Subject && d.Body == apr.BodyPreview &&
			slices.Equal(d.To, apr.To) && slices.Equal(d.Cc, apr.Cc) && slices.Equal(d.Bcc, apr.Bcc) && len(d.Attachments) == 0 && d.CalendarInvite == nil &&
			(d.BodyHTML == "" || d.BodyHTML == outbox.AgentBodyHTML(d.Body)) {
			version = outbox.DraftVersion(d)
		}
	} else if err != nil {
		return apr, err
	}
	if version != outbox.DraftVersion(d) {
		return apr, apperr.New(apperr.CodeInvalidInput, "草稿已变化或审批内容不完整，请打开草稿重新核对")
	}
	job, err := m.scheduler.SendApprovedClient(sess, apr.ID, d.ID, apr.FromEmail, version)
	if err != nil {
		return apr, err
	}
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
		return "", apperr.New(apperr.CodeMcpApprovalExpired, "该发件审批请求已超过 10 分钟有效期")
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
	m.recordDesktopDecisionAudit(sess, apr, AuditAllowed, "转入写信窗口人工微调 · "+truncatePreviewRunes(apr.Subject, 56))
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
	res, err := sess.DB.Exec(`UPDATE mcp_send_approvals SET state=?, resolved_at=? WHERE id=? AND state=? AND expires_at>?`, ApprovalRejected, now, apr.ID, ApprovalPending, now)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return apperr.New(apperr.CodeMcpApprovalExpired, "审批请求状态已变更")
	}
	m.recordDesktopDecisionAudit(sess, apr, AuditDenied, "拒绝发送并保留草稿 · "+truncatePreviewRunes(apr.Subject, 56))
	m.emitApprovalUpdated(apr.ID, apr.DraftID, ApprovalRejected, "")
	m.emitStatusChanged()
	return nil
}

func (m *Manager) recordAudit(gctx *GuardContext, toolName, summary, status, errCode, draftID, approvalID string) {
	if gctx == nil || gctx.Session == nil || gctx.Session.DB == nil {
		return
	}
	if lease := gctx.InternalLease; lease != nil && lease.EngineName == "omni" {
		summary = toolName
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
