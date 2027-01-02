package services

import (
	"context"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport"
	"omnimail/internal/syncer"
)

func (s *MailService) PendingMailImportAccounts(jobID string) ([]string, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return syncer.PendingImportAccounts(sess.Ctx, sess.DB, jobID)
}

func (s *MailService) PreviewMailImportSync(ctx context.Context, accountID, jobID string) (syncer.ImportSyncPlan, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return syncer.ImportSyncPlan{}, err
	}
	return s.importer.PreviewSync(ctx, sess, s.tokenMgr, accountID, jobID, "")
}

func (s *MailService) PreviewMailFolderSync(ctx context.Context, accountID, folderID string) (syncer.ImportSyncPlan, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return syncer.ImportSyncPlan{}, err
	}
	if folderID == "" {
		return syncer.ImportSyncPlan{}, apperr.New(apperr.CodeInvalidInput, "请选择要同步的文件夹")
	}
	return s.importer.PreviewSync(ctx, sess, s.tokenMgr, accountID, "", folderID)
}

func (s *MailService) StartMailImportSync(previewID string, createMissing bool) (mailimport.JobSnapshot, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailimport.JobSnapshot{}, err
	}
	return s.importer.StartSync(sess, s.tokenMgr, previewID, createMissing)
}

func (s *MailService) StartMailImportSyncTo(previewID string, target syncer.ImportSyncTarget) (mailimport.JobSnapshot, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailimport.JobSnapshot{}, err
	}
	return s.importer.StartSyncTo(sess, s.tokenMgr, previewID, target)
}
