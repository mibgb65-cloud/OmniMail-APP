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

const directoryInterval = time.Hour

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
	mu    sync.Mutex
	jobs  map[directoryKey]*directoryJob
	fetch func(context.Context, string, string, string) (enterprise.Snapshot, error)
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
	go func() {
		// 定期检查时间戳，使启动时尚未过期的目录也能按时更新。
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			ids, err := enterprise.MailboxIDs(sess.Ctx, sess.DB)
			if err == nil {
				for _, id := range ids {
					if sess.Ctx.Err() != nil {
						return
					}
					_ = d.refresh(sess, id, false)
				}
			}
			select {
			case <-sess.Ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (d *directorySync) OnSessionClosing(sess *profilemgr.Session) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for key := range d.jobs {
		if key.session == sess {
			delete(d.jobs, key)
		}
	}
}

func (*directorySync) OnSettingsChanged(*profilemgr.Session, config.AppSettings) {}

// 同一工作空间、同一邮箱的后台和手动刷新共用一次请求。失败时只缓存错误，不持有密码或名单。
func (d *directorySync) refresh(sess *profilemgr.Session, id string, force bool) error {
	key := directoryKey{sess, id}
	d.mu.Lock()
	if sess.Ctx.Err() != nil {
		d.mu.Unlock()
		return enterprise.ErrChanged
	}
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
	job := &directoryJob{done: make(chan struct{})}
	d.jobs[key] = job
	d.mu.Unlock()
	err := d.update(sess, id, force)
	d.mu.Lock()
	defer d.mu.Unlock()
	job.err = err
	if err == nil || errors.Is(err, enterprise.ErrAccount) || sess.Ctx.Err() != nil {
		delete(d.jobs, key)
	} else {
		delay := 5 * time.Minute
		if errors.Is(err, enterprise.ErrEAAuth) || errors.Is(err, enterprise.ErrEAAccount) {
			delay = directoryInterval
		}
		job.retryAfter = time.Now().Add(delay)
	}
	close(job.done)
	return err
}

func (d *directorySync) update(sess *profilemgr.Session, id string, force bool) error {
	ctx, cancel := context.WithTimeout(sess.Ctx, 40*time.Second)
	defer cancel()
	mailbox, err := enterprise.LookupMailbox(ctx, sess.DB, id)
	if err != nil {
		return err
	}
	age := time.Since(time.UnixMilli(mailbox.UpdatedAt))
	if !force && mailbox.Revision > 0 && age >= 0 && age < directoryInterval {
		return nil
	}
	ctx, err = accounts.ContextWithProxy(ctx, sess.DB, id)
	if err != nil {
		return enterprise.ErrSource
	}
	secret, ok := sess.Vault.Get(accounts.VaultImapPassKey(id))
	if !ok || secret == "" {
		return enterprise.ErrEAAccount
	}
	data, err := d.fetch(ctx, "ea.263.net:443", mailbox.Email, secret)
	if ctx.Err() != nil || sess.Ctx.Err() != nil {
		return enterprise.ErrSource
	}
	if err != nil {
		return err
	}
	if err = enterprise.Replace(ctx, sess.DB, mailbox, data); err != nil {
		switch err {
		case enterprise.ErrChanged, enterprise.ErrFormat, enterprise.ErrLimit:
			return err
		default:
			return apperr.New(apperr.CodeInternal, "企业通讯录保存失败，请稍后刷新")
		}
	}
	return nil
}
