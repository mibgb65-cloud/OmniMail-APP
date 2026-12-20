package services

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"omnimail/internal/apperr"
	"omnimail/internal/contacts/backup"
	"omnimail/internal/profilemgr"
)

type ContactSyncStatus struct {
	AccountID   string `json:"accountId"`
	LastSuccess int64  `json:"lastSuccess"`
	Pending     bool   `json:"pending"`
	Busy        bool   `json:"busy"`
	Problem     string `json:"problem"`
}

func syncSecret(c backup.SyncCursor) string {
	return "account:" + c.Account + ":contact-sync:" + c.Generation
}

func (s *ContactService) GetContactSync(profile string) (ContactSyncStatus, error) {
	sess, err := s.requireContactProfile(profile)
	if err != nil {
		return ContactSyncStatus{}, err
	}
	return s.auto.status(sess)
}
func (a *contactAutoSync) status(sess *profilemgr.Session) (ContactSyncStatus, error) {
	c, err := backup.Cursor(sess.Ctx, sess.DB)
	if err != nil {
		return ContactSyncStatus{}, backupFailure(err)
	}
	status := ContactSyncStatus{AccountID: c.Account, LastSuccess: c.LastSuccess, Pending: c.Dirty}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == sess && a.generation == c.Generation && c.Account != "" {
		status.Busy = a.busy
		status.Problem = a.problem
	}
	return status, nil
}

func (s *ContactService) EnableContactSync(profile, account, password string) (ContactSyncStatus, error) {
	var zero ContactSyncStatus
	sess, err := s.backupSession(profile, account)
	if err != nil {
		return zero, err
	}
	a := &s.auto
	a.operation.Lock()
	defer a.operation.Unlock()
	previous, err := backup.Cursor(sess.Ctx, sess.DB)
	if err != nil {
		return zero, backupFailure(err)
	}
	if previous.Account != "" {
		return zero, apperr.New(apperr.CodeInvalidInput, "请先关闭当前邮箱的通讯录同步")
	}
	var mailbox string
	if err = sess.DB.QueryRowContext(sess.Ctx, "SELECT lower(trim(email)) FROM accounts WHERE id=?", account).Scan(&mailbox); err != nil || mailbox == "" {
		return zero, apperr.New(apperr.CodeInvalidInput, "同步邮箱不可用")
	}
	key, err := backup.SyncKey(mailbox, password)
	if err != nil {
		return zero, err
	}
	defer clear(key)
	cursor := backup.SyncCursor{Account: account, Mailbox: mailbox, Generation: rand.Text()}
	secret := syncSecret(cursor)
	if err = sess.Vault.Set(secret, base64.StdEncoding.EncodeToString(key)); err != nil {
		return zero, backupFailure(err)
	}
	if err = backup.StartSync(sess.Ctx, sess.DB, account, mailbox, cursor.Generation); err != nil {
		_ = sess.Vault.Delete(secret)
		return zero, backupFailure(err)
	}
	a.reset(sess, cursor.Generation)
	a.wake()
	return a.status(sess)
}

func (s *ContactService) DisableContactSync(profile, account string) error {
	sess, err := s.requireContactProfile(profile)
	if err != nil {
		return err
	}
	a := &s.auto
	a.operation.Lock()
	defer a.operation.Unlock()
	c, err := backup.Cursor(sess.Ctx, sess.DB)
	if err != nil {
		return backupFailure(err)
	}
	if c.Account == "" {
		return nil
	}
	if account != c.Account {
		return apperr.New(apperr.CodeInvalidInput, "同步邮箱已更改，请重新打开通讯录")
	}
	if err = backup.StopSync(sess.Ctx, sess.DB, c); err != nil {
		return backupFailure(err)
	}
	a.reset(sess, "")
	return backupFailure(sess.Vault.Delete(syncSecret(c)))
}

func syncProblem(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, backup.ErrSyncPassword):
		return "password"
	case errors.Is(err, backup.ErrSyncHistory):
		return "history"
	default:
		return "retry"
	}
}
