package services

import "omnimail/internal/contacts"

func (s *ContactService) ListContactGroups(profileID string) ([]string, error) {
	session, err := s.requireContactProfile(profileID)
	if err != nil {
		return nil, err
	}
	return contacts.ListGroupNames(session.DB)
}

func (s *ContactService) EditContactGroup(profileID, action, source, target string, ids []string) error {
	session, err := s.requireContactProfile(profileID)
	if err != nil {
		return err
	}
	return contacts.EditGroup(session.DB, action, source, target, ids)
}
