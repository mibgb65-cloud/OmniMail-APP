package services

import (
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/followup"
	"omnimail/internal/mailfolders"
	"omnimail/internal/profilemgr"
	"time"
)

func (s *MailService) workflowSession(profileID string) (*profilemgr.Session, error) {
	sess, active, locked := s.mgr.InspectActiveState()
	if sess == nil || locked || active != profileID || sess.Ctx.Err() != nil {
		return nil, apperr.New(apperr.CodeMcpProfileInactive, "请先解锁当前工作空间")
	}
	return sess, nil
}

func (s *MailService) ListReplyReminders(profileID string) ([]followup.Reminder, error) {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return nil, err
	}
	return followup.List(sess.Ctx, sess.DB)
}

func (s *MailService) ClaimReplyReminderNotice(profileID string) (followup.Due, error) {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return followup.Due{}, err
	}
	due, err := followup.ClaimInApp(sess.Ctx, sess.DB, time.Now())
	due.ProfileID = profileID
	return due, err
}

func (s *MailService) SetReplyReminder(profileID, accountID, mailID string, days int) error {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return err
	}
	if err = followup.Set(sess.Ctx, sess.DB, accountID, mailID, days, time.Now()); err != nil {
		return err
	}
	if s.bus != nil && sess.Ctx.Err() == nil {
		s.bus.Emit(events.ReplyReminder, followup.Due{ProfileID: profileID, AccountID: accountID, MailID: mailID})
	}
	return nil
}

func (s *MailService) GetSmartFiling(profileID string) ([]mailfolders.Preference, error) {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return nil, err
	}
	return mailfolders.Preferences(sess.Ctx, sess.DB)
}

func (s *MailService) SetSmartFiling(profileID, accountID string, incoming, outgoing bool) error {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return err
	}
	return mailfolders.Configure(sess.Ctx, sess.DB, accountID, incoming, outgoing)
}

func (s *MailService) PreviewSmartFiling(profileID, accountID string) ([]mailfolders.Example, error) {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return nil, err
	}
	return mailfolders.Preview(sess.Ctx, sess.DB, accountID)
}
