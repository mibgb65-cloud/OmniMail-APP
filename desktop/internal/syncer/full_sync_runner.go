package syncer

import (
	"context"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

const (
	fullSyncMinFreeBytes  uint64 = 512 * 1024 * 1024
	fullSyncDeltaInterval        = 2 * time.Second
)

var fullSyncRetryDelays = []time.Duration{3 * time.Second, 10 * time.Second, 30 * time.Second}

func (m *Manager) SetDiskFreeProbe(fn func(dir string) uint64) {
	m.mu.Lock()
	m.diskFreeProbe = fn
	m.mu.Unlock()
}

func (m *Manager) checkFullSyncDiskSpace(dir string) bool {
	m.mu.Lock()
	probe := m.diskFreeProbe
	m.mu.Unlock()
	if probe == nil || dir == "" {
		return true
	}
	free := probe(dir)
	return free == 0 || free >= fullSyncMinFreeBytes
}

func (m *Manager) runFullSyncLoop(
	ctx context.Context, sess *profilemgr.Session, accountID string,
	includeJunk bool, runner *fullSyncRunner,
) {
	defer close(runner.done)
	defer func() {
		m.mu.Lock()
		if m.fullSyncJobs[accountID] == runner {
			delete(m.fullSyncJobs, accountID)
		}
		m.mu.Unlock()
	}()

	select {
	case m.fullSyncSem <- struct{}{}:
		defer func() { <-m.fullSyncSem }()
	case <-ctx.Done():
		return
	}

	var imapCli *imapclient.Client
	var reconnect imapReconnectFunc
	defer func() {
		if imapCli != nil {
			closeIMAPQuietly(imapCli, false)
		}
	}()

	lastDelta := time.Time{}
	dirtyDelta, failures := false, 0

	for ctx.Err() == nil {
		if !m.checkFullSyncDiskSpace(sess.ProfileDir) {
			m.finishFullSyncJob(sess, accountID, FullSyncPaused, "本地磁盘剩余空间低于 512 MB，已自动暂停全量拉取")
			break
		}
		mb, ok := pickNextFullSyncMailbox(sess.DB, accountID, includeJunk)
		if !ok {
			m.finishFullSyncJob(sess, accountID, FullSyncCompleted, "")
			break
		}
		if cur := loadAccountFullSyncState(sess.DB, accountID); cur.CurrentFolder != mb.LocalFolder {
			cur.CurrentFolder, cur.UpdatedAt = mb.LocalFolder, time.Now().UnixMilli()
			saveFullSyncJob(sess.DB, cur)
			m.emitFullSyncState(sess, accountID)
		}

		n, err := m.runFullSyncStep(ctx, sess, mb, &imapCli, &reconnect)
		if ctx.Err() != nil {
			break
		}
		if err != nil {
			failures++
			if imapCli != nil {
				closeIMAPQuietly(imapCli, true)
				imapCli = nil
			}
			if failures >= len(fullSyncRetryDelays) {
				m.finishFullSyncJob(sess, accountID, FullSyncError, err.Error())
				break
			}
			if !sleepWithContext(ctx, fullSyncRetryDelays[failures-1]) {
				break
			}
			continue
		}

		failures = 0
		st := loadAccountFullSyncState(sess.DB, accountID)
		st.FetchedCount += n
		st.CurrentFolder, st.LastError, st.UpdatedAt = mb.LocalFolder, "", time.Now().UnixMilli()
		saveFullSyncJob(sess.DB, st)
		m.emitFullSyncState(sess, accountID)

		if n > 0 {
			dirtyDelta = true
			if time.Since(lastDelta) >= fullSyncDeltaInterval {
				m.emitFullSyncDelta(sess, accountID)
				lastDelta, dirtyDelta = time.Now(), false
			}
		}
		if !sleepWithContext(ctx, fullSyncBatchPause) {
			break
		}
	}

	if dirtyDelta {
		m.emitFullSyncDelta(sess, accountID)
		m.notifyTrayUnread()
	}
}

func (m *Manager) finishFullSyncJob(sess *profilemgr.Session, accountID, state, lastErr string) {
	now := time.Now().UnixMilli()
	st := loadAccountFullSyncState(sess.DB, accountID)
	st.State, st.CurrentFolder, st.LastError, st.UpdatedAt = state, "", lastErr, now
	if state == FullSyncCompleted {
		st.CompletedAt = now
	}
	saveFullSyncJob(sess.DB, st)
	m.emitFullSyncState(sess, accountID)
}

func (m *Manager) runFullSyncStep(
	ctx context.Context, sess *profilemgr.Session, mb backfillMailboxRow,
	cli **imapclient.Client, reconnect *imapReconnectFunc,
) (int, error) {
	unlock := m.lockBackfill(mb.AccountID, mb.LocalFolder)
	defer unlock()

	m.mu.Lock()
	hook, tm, hooks := m.fullSyncBatchHook, m.tm, m.hooks
	m.mu.Unlock()
	if hook != nil {
		return hook(ctx, sess, mb, fullSyncBatchLimit, cli, reconnect)
	}

	stepCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if mb.RemoteID != "" {
		return backfillJMAPFolder(stepCtx, sess, hooks, mb, fullSyncBatchLimit)
	}
	epCfg, accDTO, err := accounts.ResolveEndpointConfig(stepCtx, sess.DB, sess.Vault, tm, mb.AccountID)
	if err != nil {
		return 0, err
	}
	stepReconnect := func() (*imapclient.Client, error) { return mailproto.ConnectIMAP(stepCtx, epCfg, nil) }
	*reconnect = stepReconnect
	if *cli == nil {
		opened, dErr := stepReconnect()
		if dErr != nil {
			return 0, dErr
		}
		*cli = opened
	}
	n, nextCli, err := backfillMailboxIMAPWithClient(stepCtx, *cli, stepReconnect, sess, hooks, accDTO, mb, fullSyncBatchLimit)
	*cli = nextCli
	return n, err
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
