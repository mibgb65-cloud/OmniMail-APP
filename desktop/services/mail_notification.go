package services

import (
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
	"omnimail/internal/syncer"
)

func (s *MailService) GetNotificationMail(target events.OpenMailIntent) (search.MailItemDTO, error) {
	sess, err := s.notificationSession(target)
	if err != nil {
		return search.MailItemDTO{}, err
	}
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	detail, err := search.GetMessageItem(sess.DB, target.MailID, true, cfg.BlockRemoteImages)
	if err != nil || detail.AccountID != target.AccountID || sess.Ctx.Err() != nil {
		return search.MailItemDTO{}, notificationMissing()
	}
	return detail, nil
}

func (s *MailService) MarkNotificationRead(target events.OpenMailIntent) error {
	sess, err := s.notificationSession(target)
	if err != nil {
		return err
	}
	accs, err := syncer.MarkReadLocalAndQueue(sess.DB, []string{target.MailID}, true)
	if err != nil {
		return err
	}
	if sess.Ctx.Err() == nil {
		if s.clearPending != nil {
			s.clearPending(target.AccountID)
		}
		s.kickSyncAndEmitDelta(sess, accs, []string{target.MailID}, nil)
	}
	return nil
}

func (s *MailService) notificationSession(target events.OpenMailIntent) (*profilemgr.Session, error) {
	if !target.Valid() {
		return nil, apperr.New(apperr.CodeInvalidInput, "邮件通知标识无效")
	}
	sess, profileID, locked := s.mgr.InspectActiveState()
	if locked && profileID == target.ProfileID {
		return nil, apperr.New(apperr.CodePinRequired, "请先解锁目标工作空间")
	}
	if sess == nil || profileID != target.ProfileID || sess.Ctx.Err() != nil {
		return nil, notificationMissing()
	}
	var exists bool
	err := sess.DB.QueryRowContext(sess.Ctx, `SELECT EXISTS(SELECT 1 FROM messages WHERE id=? AND account_id=?)`,
		target.MailID, target.AccountID).Scan(&exists)
	if err != nil || !exists {
		return nil, notificationMissing()
	}
	return sess, nil
}

func notificationMissing() error {
	return apperr.New(apperr.CodeNotFound, "通知中的邮件已不可用")
}
