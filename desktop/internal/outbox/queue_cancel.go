package outbox

import (
	"database/sql"
	"errors"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
)

func (s *Scheduler) UndoSend(sess *profilemgr.Session, jobID string) (ComposeDraftState, error) {
	return s.cancelJob(sess, jobID, true)
}

func (s *Scheduler) CancelJob(sess *profilemgr.Session, jobIDOrMsgID string) error {
	_, err := s.cancelJob(sess, jobIDOrMsgID, false)
	return err
}

// 取消必须先持久化，避免恢复草稿出错时把已撤销的邮件再次交给投递线程。
func (s *Scheduler) cancelJob(sess *profilemgr.Session, id string, undoOnly bool) (ComposeDraftState, error) {
	jobID := resolveJobID(sess.DB, id)
	nowMs := time.Now().UnixMilli()
	var accountID, msgID string
	err := sess.DB.QueryRow(`UPDATE outbox_jobs SET state='canceled',updated_at=?,last_error=?
 WHERE id=? AND ((state='undo_pending' AND not_before_at>?) OR (?=0 AND state IN ('undo_pending','scheduled','failed','failed_retry'))
 OR (state='canceled' AND last_error=?)) RETURNING account_id,message_id`,
		nowMs, apperr.CodeDraftRestoreFailed, jobID, nowMs, undoOnly, apperr.CodeDraftRestoreFailed).Scan(&accountID, &msgID)
	if errors.Is(err, sql.ErrNoRows) {
		if undoOnly {
			return ComposeDraftState{}, apperr.New(apperr.CodeUndoWindowExpired, "该邮件已不在撤销窗口内")
		}
		return ComposeDraftState{}, apperr.New(apperr.CodeNotFound, "无法取消该任务（可能已发送成功）")
	}
	if err != nil {
		return ComposeDraftState{}, err
	}
	s.removeQueuedCalendar(sess, accountID, msgID)
	defer s.emitOutboxAndDelta(sess.DB, accountID, jobID, "canceled", nowMs, "")
	if err = deleteJobMirrorMessage(sess.DB, msgID); err != nil {
		return ComposeDraftState{}, apperr.Wrap(apperr.CodeDraftRestoreFailed, "已撤销发送，发件箱和草稿未同步，请重试撤销", err)
	}
	draft, err := restoreCanceledDraft(sess.DB, jobID, nowMs)
	if errors.Is(err, sql.ErrNoRows) {
		return ComposeDraftState{}, apperr.New(apperr.CodeUndoWindowExpired, "这封邮件已撤销")
	}
	if err != nil {
		return ComposeDraftState{}, apperr.Wrap(apperr.CodeDraftRestoreFailed, "已撤销发送，草稿恢复失败，请重试撤销以恢复草稿", err)
	}
	return draft, nil
}

func restoreCanceledDraft(db *sql.DB, jobID string, nowMs int64) (ComposeDraftState, error) {
	var draft ComposeDraftState
	tx, err := db.Begin()
	if err != nil {
		return draft, err
	}
	defer tx.Rollback()
	var draftID string
	err = tx.QueryRow(`UPDATE outbox_jobs SET last_error='' WHERE id=? AND state='canceled' AND last_error=? RETURNING draft_id`, jobID, apperr.CodeDraftRestoreFailed).Scan(&draftID)
	if err != nil {
		return draft, err
	}
	if draftID != "" {
		if err = checkDraftAvailable(tx, draftID); err != nil {
			return draft, err
		}
		// 与草稿恢复一起提交，避免从草稿箱再次发送时沿用已取消的时间。
		if _, err = tx.Exec(`UPDATE drafts SET scheduled_at=0, updated_at=? WHERE id=? AND scheduled_at<>0`, nowMs, draftID); err != nil {
			return draft, err
		}
		draft, err = GetDraft(tx, draftID)
		if err != nil {
			return draft, err
		}
		if err = upsertDraftPreviewMessage(tx, draft, nowMs); err != nil {
			return draft, err
		}
	}
	return draft, tx.Commit()
}

func deleteJobMirrorMessage(tx interface {
	Exec(string, ...any) (sql.Result, error)
}, msgID string) error {
	if msgID == "" {
		return nil
	}
	if _, err := tx.Exec(`DELETE FROM messages WHERE id=?`, msgID); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM threads WHERE id=?`, "thr-"+msgID)
	return err
}
