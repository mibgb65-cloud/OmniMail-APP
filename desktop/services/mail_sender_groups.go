package services

import "omnimail/internal/search"

func (s *MailService) ListSenderGroups(profileID string) ([]search.SenderIdentity, error) {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return nil, err
	}
	return search.ListSenderGroups(sess.Ctx, sess.DB)
}

func (s *MailService) SetSenderGroup(profileID string, sender search.SenderIdentity, enabled bool) error {
	sess, err := s.workflowSession(profileID)
	if err != nil {
		return err
	}
	return search.SetSenderGroup(sess.Ctx, sess.DB, sender, enabled)
}
