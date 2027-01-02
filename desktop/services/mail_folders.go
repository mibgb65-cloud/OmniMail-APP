package services

import (
	"omnimail/internal/mailfolders"
	"omnimail/internal/syncer"
)

func (s *MailService) ListIMAPFolders() ([]mailfolders.Folder, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return mailfolders.List(sess.DB)
}

func (s *MailService) CreateIMAPFolder(accountID, parentID, name string) (mailfolders.Folder, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailfolders.Folder{}, err
	}
	f, err := syncer.CreateIMAPFolder(sess, s.tokenMgr, accountID, parentID, name)
	if current, e := s.mgr.ActiveSession(); e == nil && current == sess && s.syncer != nil && err == nil {
		_ = s.syncer.TriggerSync(accountID)
	}
	return f, err
}

func (s *MailService) RenameIMAPFolder(accountID, folderID, name string) error {
	return s.manageFolder(accountID, folderID, name, false)
}

func (s *MailService) DeleteEmptyIMAPFolder(accountID, folderID string) error {
	return s.manageFolder(accountID, folderID, "", true)
}

func (s *MailService) manageFolder(account, id, name string, remove bool) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	err = syncer.ManageIMAPFolder(sess, s.tokenMgr, account, id, name, remove)
	if current, e := s.mgr.ActiveSession(); e == nil && current == sess && s.syncer != nil && err == nil {
		_ = s.syncer.TriggerSync(account)
	}
	return err
}

func (s *MailService) CreateLocalMailFolder(accountID, parentID, name string) (mailfolders.Folder, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailfolders.Folder{}, err
	}
	return mailfolders.CreateLocal(sess.DB, accountID, parentID, name)
}

func (s *MailService) ManageLocalMailFolder(accountID, folderID, name string, remove bool) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return mailfolders.ManageLocal(sess.DB, accountID, folderID, name, remove)
}
