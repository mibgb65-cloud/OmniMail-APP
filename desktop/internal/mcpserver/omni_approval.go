package mcpserver

import (
	"database/sql"
	"errors"
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/omniagent"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

func (m *Manager) RequestOmniSend(sess *profilemgr.Session, action string) (SendApprovalDTO, error) {
	var empty SendApprovalDTO
	var draft, version, previous string
	err := sess.DB.QueryRow(`SELECT draft_id,version,COALESCE(approval_id,'') FROM omni_actions WHERE id=?`, action).Scan(&draft, &version, &previous)
	if err != nil {
		return empty, err
	}
	if previous != "" {
		prior, e := GetApprovalByID(sess.DB, previous)
		if e != nil || (prior.State != ApprovalExpired && prior.State != ApprovalRejected) {
			return prior, e
		}
	}
	d, err := outbox.GetDraft(sess.DB, draft)
	if err != nil || outbox.DraftVersion(d) != version {
		return empty, errors.New("草稿已变化，请在写信窗口核对后发送")
	}
	if len(d.Attachments) > 0 || d.BodyHTML != "" || d.CalendarInvite != nil || d.ScheduledAtUnixMs != 0 {
		return empty, errors.New("请在写信窗口检查附件、格式或日程后发送")
	}
	mode, err := accounts.GetSendMode(sess.DB, d.AccountID)
	if err != nil {
		return empty, err
	}
	if mode == accounts.SendReceiveOnly {
		return empty, accounts.ReceiveOnlyError()
	}
	var from string
	if err = sess.DB.QueryRow(`SELECT email FROM accounts WHERE id=?`, d.AccountID).Scan(&from); err != nil {
		return empty, err
	}
	if len(d.To)+len(d.Cc)+len(d.Bcc) == 0 {
		return empty, errors.New("请在写信窗口补充收件人")
	}
	client, err := ensureInternalShadowClient(sess.DB, "omni")
	if err != nil {
		return empty, err
	}
	tx, err := sess.DB.Begin()
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	if err = outbox.CheckWorkspaceDraft(tx, d.ID, version); err != nil {
		return empty, err
	}
	apr, err := writeApproval(tx, SendApprovalDTO{ClientID: client, ClientName: "Omni AI", DraftID: d.ID, AccountID: d.AccountID, FromEmail: from, To: d.To, Cc: d.Cc, Bcc: d.Bcc, Subject: d.Subject, BodyPreview: d.Body})
	if err != nil {
		return empty, err
	}
	// 同一草稿可重新申请已过期或已拒绝的审批，旧编号永远不能再次入队。
	res, err := tx.Exec(`UPDATE omni_actions SET approval_id=? WHERE id=? AND coalesce(approval_id,'')=?
        AND job_id IS NULL AND version=? AND (approval_id IS NULL OR EXISTS (
        SELECT 1 FROM mcp_send_approvals p WHERE p.id=omni_actions.approval_id AND p.state IN (?,?)))`,
		apr.ID, action, previous, version, ApprovalExpired, ApprovalRejected)
	if err != nil {
		return empty, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return empty, errors.New("这次发送请求已处理")
	}
	if err = tx.Commit(); err != nil {
		return empty, err
	}
	m.recordDesktopDecisionAudit(sess, apr, AuditPendingApproval, "Omni AI 请求确认发送")
	m.emitApprovalUpdated(apr.ID, d.ID, ApprovalPending, "")
	m.notifyApprovalRequest("Omni AI")
	return apr, nil
}

func (m *Manager) approveOmni(sess *profilemgr.Session, apr SendApprovalDTO) (SendApprovalDTO, error) {
	var action, turn string
	err := sess.DB.QueryRowContext(sess.Ctx, `SELECT id,run_id FROM omni_actions WHERE approval_id=? AND draft_id=? AND job_id IS NULL`, apr.ID, apr.DraftID).Scan(&action, &turn)
	if err != nil || !strings.HasPrefix(action, turn+"/") {
		return apr, omniagent.ErrStale
	}
	rt := omniagent.Runtime{Session: sess}
	if err = rt.CheckSend(sess.Ctx, turn, strings.TrimPrefix(action, turn+"/")); err != nil {
		if errors.Is(err, omniagent.ErrScope) || errors.Is(err, omniagent.ErrStale) {
			_ = m.RejectSendRequest(sess, apr.ID)
		}
		return apr, err
	}
	if m.scheduler == nil {
		return apr, errors.New("发件箱尚未就绪")
	}
	job, err := m.scheduler.SendApprovedOmni(sess, apr.ID, apr.DraftID, apr.FromEmail, func(tx *sql.Tx) error {
		return rt.CheckSendSources(sess.Ctx, tx, turn, strings.TrimPrefix(action, turn+"/"))
	})
	if err != nil {
		return apr, err
	}
	m.recordDesktopDecisionAudit(sess, apr, AuditAllowed, "已确认并加入发件箱")
	m.emitApprovalUpdated(apr.ID, apr.DraftID, ApprovalApproved, job.ID)
	m.emitStatusChanged()
	return GetApprovalByID(sess.DB, apr.ID)
}

func (m *Manager) UndoOmniSend(sess *profilemgr.Session, turn, action string) error {
	if m.scheduler == nil {
		return errors.New("发件箱尚未就绪")
	}
	var job string
	err := sess.DB.QueryRow(`SELECT job_id FROM omni_actions WHERE id=? AND run_id=? AND job_id IS NOT NULL`, action, turn).Scan(&job)
	if err != nil {
		return errors.New("请在发件箱查看当前发送状态")
	}
	_, err = m.scheduler.UndoSend(sess, job)
	return err
}
