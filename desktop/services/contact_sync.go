package services

import (
	"context"
	"errors"
	"sync"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/contacts/enterprise"
	"omnimail/internal/profilemgr"
)

const (
	directoryInterval      = time.Hour
	directoryCheckInterval = 5 * time.Minute
	eaDirectoryAddr        = "ea.263.net:443"
)

type directoryKey struct {
	session   *profilemgr.Session
	accountID string
}

type directoryJob struct {
	done       chan struct{}
	err        error
	retryAfter time.Time
}

type directorySync struct {
	mu     sync.Mutex
	active *profilemgr.Session
	jobs   map[directoryKey]*directoryJob
	fetch  func(context.Context, string, string, string) (enterprise.Snapshot, error)
}

func (s *AccountService) refreshDirectory(sess *profilemgr.Session, id string) {
	if s.directory != nil {
		go s.directory.refresh(sess, id, true)
	}
}

func AttachDirectorySync(contacts *ContactService, mail *AccountService) {
	contacts.tokenMgr = mail.tokenMgr
	contacts.attachContactSync(mail)
	mail.directory = &contacts.directory
	contacts.mgr.RegisterHook(&contacts.directory)
}

func (d *directorySync) OnSessionOpened(sess *profilemgr.Session) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.active == sess || sess.Ctx.Err() != nil {
		return
	}
	d.active = sess
	go func() {
		ticker := time.NewTicker(directoryCheckInterval)
		defer ticker.Stop()
		for {
			d.checkDue(sess)
			select {
			case <-sess.Ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (d *directorySync) checkDue(sess *profilemgr.Session) {
	ids, err := enterprise.MailboxIDs(sess.Ctx, sess.DB)
	if err != nil {
		return
	}
	for _, id := range ids {
		if sess.Ctx.Err() != nil {
			return
		}
		_ = d.refresh(sess, id, false)
	}
}

func (d *directorySync) OnSessionClosing(sess *profilemgr.Session) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.active == sess {
		d.active = nil
	}
	for key := range d.jobs {
		if key.session == sess {
			delete(d.jobs, key)
		}
	}
}

func (*directorySync) OnSettingsChanged(*profilemgr.Session, config.AppSettings) {}

// 同一空间和邮箱共用一次刷新。失败后保留错误并退避，强制刷新可立即重试。
func (d *directorySync) refresh(sess *profilemgr.Session, id string, force bool) error {
	box, err := enterprise.LookupMailbox(sess.Ctx, sess.DB, id)
	if sess.Ctx.Err() != nil {
		return enterprise.ErrChanged
	}
	if err != nil {
		return err
	}
	key := directoryKey{sess, id}
	d.mu.Lock()
	if job := d.jobs[key]; job != nil {
		if job.retryAfter.IsZero() {
			d.mu.Unlock()
			select {
			case <-job.done:
				return job.err
			case <-sess.Ctx.Done():
				return enterprise.ErrChanged
			}
		}
		if !force && time.Now().Before(job.retryAfter) {
			d.mu.Unlock()
			return job.err
		}
	}
	age := time.Since(time.UnixMilli(box.UpdatedAt))
	if !force && box.Revision > 0 && age >= 0 && age < directoryInterval {
		d.mu.Unlock()
		return nil
	}
	job := &directoryJob{done: make(chan struct{})}
	d.jobs[key] = job
	d.mu.Unlock()

	err = d.update(sess, box)
	d.mu.Lock()
	defer d.mu.Unlock()
	if sess.Ctx.Err() != nil {
		err = enterprise.ErrChanged
	}
	job.err = err
	if d.jobs[key] == job {
		if err == nil || errors.Is(err, enterprise.ErrAccount) || errors.Is(err, enterprise.ErrChanged) {
			delete(d.jobs, key)
		} else {
			delay := directoryCheckInterval
			if errors.Is(err, enterprise.ErrEAAuth) || errors.Is(err, enterprise.ErrEAAccount) {
				delay = directoryInterval
			}
			job.retryAfter = time.Now().Add(delay)
		}
	}
	close(job.done)
	return err
}

func (d *directorySync) update(sess *profilemgr.Session, box enterprise.Mailbox) error {
	ctx, cancel := context.WithTimeout(sess.Ctx, 40*time.Second)
	defer cancel()
	ctx, err := accounts.ContextWithProxy(ctx, sess.DB, box.ID)
	if err != nil {
		return enterprise.ErrSource
	}
	if sess.Vault == nil {
		return enterprise.ErrEAAccount
	}
	secret, ok := sess.Vault.Get(accounts.VaultImapPassKey(box.ID))
	if !ok || secret == "" {
		return enterprise.ErrEAAccount
	}
	data, err := d.fetch(ctx, eaDirectoryAddr, box.Email, secret)
	if sess.Ctx.Err() != nil {
		return enterprise.ErrChanged
	}
	if ctx.Err() != nil {
		return enterprise.ErrSource
	}
	if err != nil {
		return err
	}
	if err = enterprise.Replace(ctx, sess.DB, box, data); err != nil {
		switch err {
		case enterprise.ErrChanged, enterprise.ErrFormat, enterprise.ErrLimit:
			return err
		default:
			return apperr.New(apperr.CodeInternal, "企业通讯录保存失败，请稍后重试")
		}
	}
	return nil
}
