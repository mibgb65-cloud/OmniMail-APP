package services

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

func (s *MailService) SetCalendarCompleted(ctx context.Context, profileID, accountID, uid string, done bool) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	if profileID != sess.Meta.ID {
		return apperr.New(apperr.CodeInvalidInput, "工作空间已切换，请刷新后重试")
	}
	if err := setCalendarCompleted(ctx, sess.DB, accountID, uid, done); err != nil {
		return err
	}
	if s.bus != nil {
		s.bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{ProfileID: sess.Meta.ID})
	}
	return nil
}

func setCalendarCompleted(ctx context.Context, db *sql.DB, accountID, uid string, done bool) error {
	if strings.TrimSpace(accountID) == "" || len(accountID) > 512 || strings.TrimSpace(uid) == "" || len(uid) > 4096 {
		return apperr.New(apperr.CodeInvalidInput, "无效的日程标识")
	}
	var stamp int64
	if done {
		stamp = time.Now().UnixMilli()
	}
	result, err := db.ExecContext(ctx, `UPDATE calendar_events SET completed_at=CASE WHEN ?>0 AND completed_at>0 THEN completed_at ELSE ? END
 WHERE account_id=? AND uid=? AND method<>'CANCEL' AND rsvp_status<>'declined'`, stamp, stamp, accountID, uid)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.New(apperr.CodeNotFound, "日程已取消或不存在，请刷新列表")
	}
	return nil
}
