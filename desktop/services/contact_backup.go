package services

import (
	"errors"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts/backup"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

func (s *ContactService) backupSession(profile, account string) (*profilemgr.Session, error) {
	sess, err := s.requireContactProfile(profile)
	if err != nil {
		return nil, err
	}
	invalid := apperr.New(apperr.CodeInvalidInput, "请选择当前工作空间中的 IMAP 邮箱")
	if account == "" || len(account) > 512 || strings.TrimSpace(account) != account {
		return nil, invalid
	}
	var ok bool
	err = sess.DB.QueryRowContext(sess.Ctx, `SELECT EXISTS(SELECT 1 FROM accounts
 WHERE id=? AND protocol='imap' AND provider NOT IN ('workbuddy','muse','local-archive','jmap')
 AND trim(imap_host)<>'' AND imap_port>0)`, account).Scan(&ok)
	if err != nil || !ok {
		return nil, invalid
	}
	return sess, nil
}

func backupFailure(err error) error {
	var known *apperr.AppError
	if err == nil || errors.As(err, &known) {
		return err
	}
	return apperr.New(apperr.CodeInternal, "通讯录备份操作失败，请检查邮箱连接和本机数据")
}

func (s *ContactService) BackupContacts(profile, account, password string) (backup.Summary, error) {
	var zero backup.Summary
	sess, err := s.backupSession(profile, account)
	if err != nil {
		return zero, err
	}
	if !s.backupMu.TryLock() {
		return zero, apperr.New(apperr.CodeInvalidInput, "正在处理通讯录备份")
	}
	defer s.backupMu.Unlock()
	data, summary, err := backup.Export(sess.Ctx, sess.DB, password)
	if err != nil {
		return zero, backupFailure(err)
	}
	if err = syncer.SaveContacts(sess, s.tokenMgr, account, data); err != nil {
		return zero, backupFailure(err)
	}
	return summary, nil
}

func (s *ContactService) ListContactBackups(profile, account string) ([]syncer.ContactBackup, error) {
	sess, err := s.backupSession(profile, account)
	if err != nil {
		return nil, err
	}
	versions, err := syncer.ContactBackups(sess, s.tokenMgr, account)
	return versions, backupFailure(err)
}

func (s *ContactService) RestoreContacts(profile, account, password string, version syncer.ContactBackup) (backup.Summary, error) {
	var zero backup.Summary
	sess, err := s.backupSession(profile, account)
	if err != nil {
		return zero, err
	}
	if err = backup.CheckPassword(password); err != nil {
		return zero, err
	}
	if version.UID == 0 || version.Validity == 0 {
		return zero, apperr.New(apperr.CodeInvalidInput, "请选择有效备份")
	}
	if !s.backupMu.TryLock() {
		return zero, apperr.New(apperr.CodeInvalidInput, "正在处理通讯录备份")
	}
	defer s.backupMu.Unlock()
	data, err := syncer.LoadContacts(sess, s.tokenMgr, account, version)
	if err != nil {
		return zero, backupFailure(err)
	}
	current, err := s.backupSession(profile, account)
	if err != nil || current != sess {
		return zero, apperr.New(apperr.CodeInvalidInput, "邮箱已切换，请重新打开通讯录")
	}
	result, err := backup.Restore(sess.Ctx, sess.DB, password, data)
	return result, backupFailure(err)
}
