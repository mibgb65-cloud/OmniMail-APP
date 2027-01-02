package outbox

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

const omniUndoSeconds = 10

var errApprovalChanged = errors.New("草稿、发件身份或审批状态已变化，请重新核对后发送")

func DraftVersion(d ComposeDraftState) string {
	d.SavedAt = ""
	d.Minimized = false
	d.ShowCcBcc = false
	d.UnlockIdentity = false
	d.InlineAiOpen = false
	d.ScheduledAt = ""
	raw, _ := json.Marshal(d)
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

// 操作记录与草稿同一事务提交。用户仅能更新预览时选定且版本一致的草稿。
func SaveOmniReply(sess *profilemgr.Session, runID, action, mailID, draftID, version, body string) (ComposeDraftState, error) {
	db := sess.DB
	var existing string
	err := db.QueryRow(`SELECT draft_id FROM omni_actions WHERE id=?`, action).Scan(&existing)
	if err == nil {
		return GetDraft(db, existing)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return ComposeDraftState{}, err
	}
	d := ComposeDraftState{Mode: "reply"}
	if draftID == "" {
		settings := config.LoadProfileSettings(sess.ProfileDir)
		err = populateReplyOrForwardDraft(db, settings, mailID, "reply", &d)
	} else {
		d, err = GetDraft(db, draftID)
		if err == nil && DraftVersion(d) != version {
			return ComposeDraftState{}, errApprovalChanged
		}
	}
	if err != nil {
		return ComposeDraftState{}, err
	}
	if draftID != "" && d.BodyHTML != "" {
		return ComposeDraftState{}, errors.New("这份草稿包含富文本，请在写信窗口中追加内容")
	}
	if draftID != "" && d.Body != "" {
		body = d.Body + "\n\n" + body
	}
	d.Body, d.BodyHTML = body, ""
	return saveWithUpdate(db, d, func(tx *sql.Tx, saved ComposeDraftState) error {
		if draftID == "" {
			if err := markAutomationDraft(tx, saved); err != nil {
				return err
			}
		} else {
			if err := CheckWorkspaceDraft(tx, draftID, version); err != nil {
				return err
			}
		}
		_, e := tx.Exec(`INSERT INTO omni_actions(id,run_id,draft_id,version) VALUES(?,?,?,?)`, action, runID, saved.ID, DraftVersion(saved))
		return e
	})
}

type approvedDraft struct {
	approval, version, draft, from string
	workspaceLimit                 int
	clientApproval                 bool
	checkSources                   func(*sql.Tx) error
}

func (g approvedDraft) matches(d ComposeDraftState) bool {
	if d.ID != g.draft || g.version != DraftVersion(d) || d.ScheduledAtUnixMs != 0 {
		return false
	}
	if g.clientApproval {
		return true // 桌面审批已绑定包含正文和附件信息的完整草稿版本。
	}
	if len(d.Attachments) != 0 || d.CalendarInvite != nil {
		return false
	}
	return d.BodyHTML == "" || g.workspaceLimit > 0 && d.BodyHTML == AgentBodyHTML(d.Body)
}

func (g approvedDraft) bind(tx *sql.Tx, jobID string) error {
	d, err := GetDraft(tx, g.draft)
	if err != nil || !g.matches(d) {
		return errApprovalChanged
	}
	if g.checkSources != nil {
		if err := g.checkSources(tx); err != nil {
			return err
		}
	}
	if g.workspaceLimit > 0 {
		var awaiting bool
		if err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM mcp_send_approvals
 WHERE draft_id=? AND state='pending_approval' AND expires_at>?)`, d.ID, time.Now().UnixMilli()).Scan(&awaiting); err != nil {
			return err
		}
		if awaiting {
			return apperr.New(apperr.CodeInvalidInput, "这封草稿已有待确认的发送请求，请在审批面板处理")
		}
		var ok bool
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM accounts WHERE id=? AND email=? AND send_mode<>'receive-only')`, d.AccountID, g.from).Scan(&ok); err != nil || !ok {
			return errApprovalChanged
		}
		// 当前任务也在本事务中。以实际入队为准，操作日志轮换和清空均不影响一小时限额。
		var total int
		since := time.Now().Add(-time.Hour).UnixMilli()
		err = tx.QueryRow(`SELECT count(*) FROM outbox_jobs WHERE created_at>=?
 AND CASE WHEN json_valid(envelope_json) THEN json_extract(envelope_json,'$.omniDirect') END=1`, since).Scan(&total)
		if err != nil {
			return err
		}
		if total > g.workspaceLimit {
			return apperr.New(apperr.CodeMcpRateLimited, fmt.Sprintf("已达 Omni AI 每小时发送上限（%d 封/小时）", g.workspaceLimit))
		}
		return nil
	}
	now := time.Now().UnixMilli()
	res, err := tx.Exec(`UPDATE mcp_send_approvals SET state='approved',resolved_at=?,outbox_job_id=?
 WHERE id=? AND draft_id=? AND account_id=? AND from_email=(SELECT email FROM accounts WHERE id=? AND send_mode<>'receive-only') AND state='pending_approval' AND expires_at>?`,
		now, jobID, g.approval, g.draft, d.AccountID, d.AccountID, now)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errApprovalChanged
	}
	if g.clientApproval {
		return nil
	}
	res, err = tx.Exec(`UPDATE omni_actions SET job_id=? WHERE approval_id=? AND version=? AND job_id IS NULL`, jobID, g.approval, g.version)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errApprovalChanged
	}
	return nil
}

func (s *Scheduler) SendApprovedClient(sess *profilemgr.Session, approval, draft, from, version string) (OutboxJobDTO, error) {
	guard := approvedDraft{approval: approval, draft: draft, from: from, version: version, clientApproval: true}
	return s.sendDraft(sess, SendDraftRequest{DraftID: draft, MinUndoSeconds: omniUndoSeconds}, &guard)
}

func (s *Scheduler) SendApprovedOmni(sess *profilemgr.Session, approval, draft, from string, check func(*sql.Tx) error) (OutboxJobDTO, error) {
	g := approvedDraft{approval: approval, draft: draft, from: from, checkSources: check}
	err := sess.DB.QueryRow(`SELECT version FROM omni_actions WHERE approval_id=? AND draft_id=? AND job_id IS NULL`, approval, draft).Scan(&g.version)
	if err != nil {
		return OutboxJobDTO{}, errApprovalChanged
	}
	return s.sendDraft(sess, SendDraftRequest{DraftID: draft, MinUndoSeconds: omniUndoSeconds}, &g)
}

// SendWorkspaceDraft 只允许队列接收已核对正文、收件人和发件身份的同一版草稿。
func (s *Scheduler) SendWorkspaceDraft(sess *profilemgr.Session, draft, version, from string, workspaceLimit int, check func(*sql.Tx) error) (OutboxJobDTO, error) {
	if workspaceLimit <= 0 {
		return OutboxJobDTO{}, errApprovalChanged
	}
	guard := approvedDraft{draft: draft, version: version, from: from, workspaceLimit: workspaceLimit, checkSources: check}
	return s.sendDraft(sess, SendDraftRequest{DraftID: draft, MinUndoSeconds: omniUndoSeconds}, &guard)
}
