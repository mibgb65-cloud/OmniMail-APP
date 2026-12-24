package outbox

import (
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

// prepareDraftForSend 在落盘草稿与入队发件箱前统一校验发件身份锁和收件人有效性。
func prepareDraftForSend(sess *profilemgr.Session, req SendDraftRequest) (ComposeDraftState, error) {
	if req.Draft != nil {
		cp := *req.Draft
		if req.DraftID != "" {
			cp.ID = req.DraftID
		}
		if req.UnlockIdentity {
			cp.UnlockIdentity = true
		}
		if err := VerifyDraftIdentityLock(sess.DB, cp.ID, cp.AccountID, cp.UnlockIdentity); err != nil {
			return ComposeDraftState{}, err
		}
		if _, _, _, err := mailproto.ValidateOutgoingRecipients(cp.To, cp.Cc, cp.Bcc); err != nil {
			return ComposeDraftState{}, err
		}
		return SaveDraft(sess.DB, cp)
	}
	draft, err := GetDraft(sess.DB, req.DraftID)
	if err != nil {
		return ComposeDraftState{}, err
	}
	if err := VerifyDraftIdentityLock(sess.DB, draft.ID, draft.AccountID, req.UnlockIdentity); err != nil {
		return ComposeDraftState{}, err
	}
	if _, _, _, err := mailproto.ValidateOutgoingRecipients(draft.To, draft.Cc, draft.Bcc); err != nil {
		return ComposeDraftState{}, err
	}
	return draft, nil
}

func (s *Scheduler) SendNow(sess *profilemgr.Session, jobID string) error {
	return s.expediteJob(sess, jobID, false)
}

func (s *Scheduler) expediteJob(sess *profilemgr.Session, jobID string, retry bool) error {
	jobID = resolveJobID(sess.DB, jobID)
	nowMs := time.Now().UnixMilli()
	res, err := sess.DB.Exec(`
		UPDATE outbox_jobs SET state='undo_pending', not_before_at=?, updated_at=?
		WHERE id=? AND ((state IN ('undo_pending','scheduled') AND not_before_at>?)
        OR (? AND state IN ('failed','failed_retry')))
	`, nowMs, nowMs, jobID, nowMs, retry)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.New(apperr.CodeNotFound, "发件任务不存在或正在发送中")
	}
	s.bus.Emit(events.OutboxUpdated, events.OutboxUpdatedPayload{JobID: jobID, State: "undo_pending", NotBeforeAt: nowMs})
	s.notifyWake()
	return nil
}

func (s *Scheduler) RetryJob(sess *profilemgr.Session, jobIDOrMsgID string) error {
	return s.expediteJob(sess, jobIDOrMsgID, true)
}
