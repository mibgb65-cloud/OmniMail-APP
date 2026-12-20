package services

import (
	"omnimail/internal/apperr"
	"omnimail/internal/contacts/enterprise"
	"omnimail/internal/profilemgr"
)

func (s *ContactService) directorySession(profileID, accountID string) (*profilemgr.Session, error) {
	sess, current, locked := s.mgr.InspectActiveState()
	if locked {
		return nil, apperr.New(apperr.CodePinRequired, "工作空间已锁定，请先解锁")
	}
	if sess == nil || sess.Ctx.Err() != nil || profileID == "" || current != profileID {
		return nil, enterprise.ErrChanged
	}
	if _, err := enterprise.LookupMailbox(sess.Ctx, sess.DB, accountID); err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *ContactService) GetEnterpriseDirectory(profileID, accountID string) (enterprise.Directory, error) {
	sess, err := s.directorySession(profileID, accountID)
	if err != nil {
		return enterprise.Directory{}, err
	}
	result, err := enterprise.Load(sess.Ctx, sess.DB, accountID)
	if err != nil || sess.Ctx.Err() != nil {
		return enterprise.Directory{}, enterprise.ErrChanged
	}
	return result, nil
}

func (s *ContactService) SyncEnterpriseDirectory(profileID, accountID string, force bool) (enterprise.Directory, error) {
	sess, err := s.directorySession(profileID, accountID)
	if err != nil {
		return enterprise.Directory{}, err
	}
	if err = s.directory.refresh(sess, accountID, force); err != nil {
		return enterprise.Directory{}, err
	}
	if sess.Ctx.Err() != nil {
		return enterprise.Directory{}, enterprise.ErrChanged
	}
	return s.GetEnterpriseDirectory(profileID, accountID)
}

func (s *ContactService) SuggestEnterpriseRecipients(profileID, accountID, query string) ([]enterprise.Member, error) {
	sess, err := s.directorySession(profileID, accountID)
	if err != nil {
		return nil, err
	}
	members, err := enterprise.Suggest(sess.Ctx, sess.DB, accountID, query)
	if err != nil || sess.Ctx.Err() != nil {
		return nil, enterprise.ErrChanged
	}
	return members, nil
}
