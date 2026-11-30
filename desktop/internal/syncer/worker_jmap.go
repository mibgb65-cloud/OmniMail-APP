package syncer

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/jmap"
	"omnimail/internal/search"
)

const jmapPageSize = 20

type jmapSync struct {
	ctx   context.Context
	w     *SyncWorker
	acc   accounts.EmailAccountDTO
	cli   *jmap.Client
	boxes map[string]jmap.Mailbox
	delta events.MailDeltaPayload
}

func (w *SyncWorker) runJMAPSync(acc accounts.EmailAccountDTO, start time.Time) error {
	w.reportStatus("syncing", "", 0)
	w.emitSyncProgress("syncing", "正在同步 JMAP 邮件…")
	cli, err := accounts.OpenJMAP(w.ctx, w.sess.DB, w.sess.Vault, acc)
	if err == nil {
		defer cli.Close()
		s := jmapSync{ctx: w.ctx, w: w, acc: acc, cli: cli, delta: events.MailDeltaPayload{AccountID: acc.ID}}
		err = s.sync()
		s.emitDelta()
	}
	if w.ctx.Err() != nil {
		return w.ctx.Err()
	}
	if err != nil {
		status := "error"
		if apperr.CodeOf(err) == apperr.CodeAuthExpired {
			status = "auth-expired"
		}
		w.reportStatus(status, err.Error(), 0)
		w.emitSyncProgress("failed", "JMAP 同步失败")
		AppendSyncLog(w.sess.DB, w.sess.ProfileDir, acc.ID, "JMAP", "error", "sync", time.Since(start).Milliseconds(), "JMAP 同步失败", err.Error())
		return err
	}
	w.finishSyncProgress(true, false, "")
	AppendSyncLog(w.sess.DB, w.sess.ProfileDir, acc.ID, "JMAP", "info", "sync", time.Since(start).Milliseconds(), "JMAP 同步完成", "")
	return nil
}

func (s *jmapSync) db() *sql.DB { return s.w.sess.DB }

func (s *jmapSync) sync() error {
	var emailState, mailboxState string
	if err := s.db().QueryRowContext(s.ctx, `SELECT jmap_email_state,jmap_mailbox_state FROM accounts WHERE id=?`,
		s.acc.ID).Scan(&emailState, &mailboxState); err != nil {
		return err
	}
	mailboxes, err := s.cli.DiscoverMailboxes(s.ctx)
	if err != nil {
		return err
	}
	if err := s.saveMailboxes(mailboxes.List); err != nil {
		return err
	}
	queueErr := s.flushQueue()
	if apperr.CodeOf(queueErr) == apperr.CodeAuthExpired {
		return queueErr
	}
	if emailState == "" || mailboxState == "" {
		return s.realign(mailboxes.State, queueErr)
	}
	for {
		page, err := s.cli.ChangesAndSync(s.ctx, emailState, mailboxState)
		if apperr.CodeOf(err) == apperr.CodeJMAPStateExpired {
			return s.realign(mailboxes.State, queueErr)
		}
		if err != nil {
			return err
		}
		if page.Mailbox.NewState != mailboxes.State {
			mailboxes, err = s.cli.DiscoverMailboxes(s.ctx)
			if err != nil {
				return err
			}
			if err := s.saveMailboxes(mailboxes.List); err != nil {
				return err
			}
		}
		if err := s.applyPage(page); err != nil {
			return err
		}
		emailState, mailboxState = page.Email.NewState, page.Mailbox.NewState
		if err := s.saveStates(emailState, mailboxState); err != nil {
			return err
		}
		if !page.Email.HasMoreChanges && !page.Mailbox.HasMoreChanges {
			if queueErr != nil {
				return queueErr
			}
			return s.flushQueue()
		}
	}
}

func (s *jmapSync) realign(mailboxState string, queueErr error) error {
	if err := s.align(mailboxState); err != nil {
		return errors.Join(err, queueErr)
	}
	s.w.Trigger()
	return queueErr
}

func (s *jmapSync) saveStates(emailState, mailboxState string) error {
	_, err := s.db().ExecContext(s.ctx, `UPDATE accounts SET jmap_email_state=?,jmap_mailbox_state=? WHERE id=?`,
		emailState, mailboxState, s.acc.ID)
	return err
}

func (s *jmapSync) emitDelta() {
	if s.w.bus != nil {
		counts, _ := search.GetFolderCounts(s.db(), "")
		s.delta.FolderCounts = counts.Counts
		s.w.bus.Emit(events.MailDelta, s.delta)
	}
}
