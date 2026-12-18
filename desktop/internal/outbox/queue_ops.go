package outbox

import (
	"database/sql"
	"time"

	"omnimail/internal/apperr"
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

// UndoSend 在 undo_pending 窗口内原子取消发送并还原回草稿状态（零网络请求）。
func (s *Scheduler) UndoSend(sess *profilemgr.Session, jobID string) (ComposeDraftState, error) {
	jobID = resolveJobID(sess.DB, jobID)
	nowMs := time.Now().UnixMilli()
	res, err := sess.DB.Exec(`UPDATE outbox_jobs SET state='canceled', updated_at=? WHERE id=? AND state='undo_pending'`, nowMs, jobID)
	if err != nil {
		return ComposeDraftState{}, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ComposeDraftState{}, apperr.New(apperr.CodeUndoWindowExpired, "邮件已发出，无法撤回")
	}

	var accID, draftID, msgID string
	_ = sess.DB.QueryRow(`SELECT account_id, draft_id, message_id FROM outbox_jobs WHERE id=?`, jobID).Scan(&accID, &draftID, &msgID)
	deleteJobMirrorMessage(sess.DB, msgID)
	s.removeQueuedCalendar(sess, accID, msgID)
	defer s.emitOutboxAndDelta(sess.DB, accID, jobID, "canceled", nowMs, "")
	if draftID == "" {
		return ComposeDraftState{}, nil
	}
	d, err := GetDraft(sess.DB, draftID)
	if err == nil {
		upsertDraftPreviewMessage(sess.DB, d, nowMs)
	}
	return d, err
}

func deleteJobMirrorMessage(db *sql.DB, msgID string) {
	if msgID == "" {
		return
	}
	_, _ = db.Exec(`DELETE FROM messages WHERE id=?`, msgID)
	_, _ = db.Exec(`DELETE FROM threads WHERE id=?`, "thr-"+msgID)
}

func (s *Scheduler) SendNow(sess *profilemgr.Session, jobID string) error {
	jobID = resolveJobID(sess.DB, jobID)
	nowMs := time.Now().UnixMilli()
	res, err := sess.DB.Exec(`
		UPDATE outbox_jobs SET state='undo_pending', not_before_at=?, updated_at=?
		WHERE id=? AND state IN ('undo_pending', 'scheduled', 'failed', 'failed_retry')
	`, nowMs, nowMs, jobID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.New(apperr.CodeNotFound, "发件任务不存在或正在投递中")
	}
	s.notifyWake()
	s.spawnProcessDueJobs(sess)
	return nil
}

func (s *Scheduler) RetryJob(sess *profilemgr.Session, jobIDOrMsgID string) error {
	jobID := resolveJobID(sess.DB, jobIDOrMsgID)
	return s.SendNow(sess, jobID)
}

func (s *Scheduler) CancelJob(sess *profilemgr.Session, jobIDOrMsgID string) error {
	jobID := resolveJobID(sess.DB, jobIDOrMsgID)
	nowMs := time.Now().UnixMilli()
	var accID, draftID, msgID string
	_ = sess.DB.QueryRow(`SELECT account_id, draft_id, message_id FROM outbox_jobs WHERE id=?`, jobID).Scan(&accID, &draftID, &msgID)
	res, err := sess.DB.Exec(`
		UPDATE outbox_jobs SET state='canceled', updated_at=?
		WHERE id=? AND state IN ('undo_pending', 'scheduled', 'failed', 'failed_retry')
	`, nowMs, jobID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.New(apperr.CodeNotFound, "无法取消该任务（可能已成功投递）")
	}
	deleteJobMirrorMessage(sess.DB, msgID)
	s.removeQueuedCalendar(sess, accID, msgID)
	if draftID != "" {
		if d, dErr := GetDraft(sess.DB, draftID); dErr == nil {
			upsertDraftPreviewMessage(sess.DB, d, nowMs)
		}
	}
	s.emitOutboxAndDelta(sess.DB, accID, jobID, "canceled", nowMs, "")
	return nil
}
