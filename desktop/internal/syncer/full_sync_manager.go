package syncer

import (
	"context"
	"errors"
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
)

const fullSyncMaxConcurrency = 2

type fullSyncRunner struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type fullSyncBatchFunc func(context.Context, *profilemgr.Session, backfillMailboxRow, int, func(backfillStep)) error

func (m *Manager) activeSession() (*profilemgr.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sess == nil {
		return nil, apperr.New(apperr.CodeInternal, "当前工作空间尚未就绪")
	}
	return m.sess, nil
}

func (m *Manager) GetFullSyncStates() ([]FullSyncStateDTO, error) {
	sess, err := m.activeSession()
	if err != nil {
		return nil, err
	}
	return m.listFullSyncStates(sess)
}

func (m *Manager) StartFullHistorySync(accountID string, includeJunk bool) ([]FullSyncStateDTO, error) {
	m.fullSyncControl.Lock()
	defer m.fullSyncControl.Unlock()
	sess, err := m.activeSession()
	if err != nil {
		return nil, err
	}
	targets, err := resolveFullSyncTargetAccounts(sess, strings.TrimSpace(accountID))
	if err != nil {
		return nil, err
	}
	for _, id := range targets {
		if err := m.launchFullSyncForAccount(sess, id, includeJunk); err != nil {
			return nil, err
		}
	}
	return m.listFullSyncStates(sess)
}

func (m *Manager) PauseFullHistorySync(accountID string) ([]FullSyncStateDTO, error) {
	return m.stopFullHistorySync(accountID, FullSyncPaused)
}

func (m *Manager) CancelFullHistorySync(accountID string) ([]FullSyncStateDTO, error) {
	return m.stopFullHistorySync(accountID, FullSyncIdle)
}

func (m *Manager) stopFullHistorySync(accountID, nextState string) ([]FullSyncStateDTO, error) {
	m.fullSyncControl.Lock()
	defer m.fullSyncControl.Unlock()
	sess, err := m.activeSession()
	if err != nil {
		return nil, err
	}
	accountID = strings.TrimSpace(accountID)
	var wait []*fullSyncRunner
	m.mu.Lock()
	for id, runner := range m.fullSyncJobs {
		if accountID == "" || id == accountID {
			runner.cancel()
			wait = append(wait, runner)
		}
	}
	m.mu.Unlock()
	for _, runner := range wait {
		<-runner.done
	}
	states, err := m.listFullSyncStates(sess)
	if err != nil {
		return nil, err
	}
	var persistErr error
	for _, st := range states {
		if accountID != "" && st.AccountID != accountID {
			continue
		}
		if accountID == "" && st.State != FullSyncRunning && st.State != FullSyncPaused && st.State != FullSyncError {
			continue
		}
		st.State, st.CurrentFolder, st.Phase, st.LastError = nextState, "", "", ""
		if nextState == FullSyncIdle {
			st.FetchedCount, st.StartedAt, st.CompletedAt = 0, 0, 0
		}
		persistErr = errors.Join(persistErr, m.publishFullSyncState(sess, &st))
	}
	if persistErr != nil {
		return nil, persistErr
	}
	return m.listFullSyncStates(sess)
}

func (m *Manager) stopAllFullSyncUnlocked() {
	for id, r := range m.fullSyncJobs {
		r.cancel()
		delete(m.fullSyncJobs, id)
	}
	m.fullSyncSnapshots = nil
}

func (m *Manager) launchFullSyncForAccount(sess *profilemgr.Session, id string, includeJunk bool) error {
	m.mu.Lock()
	if m.sess != sess || sess.Ctx.Err() != nil {
		m.mu.Unlock()
		return context.Canceled
	}
	if m.fullSyncJobs == nil {
		m.fullSyncJobs = make(map[string]*fullSyncRunner)
		m.fullSyncSem = make(chan struct{}, fullSyncMaxConcurrency)
	}
	if m.fullSyncJobs[id] != nil {
		m.mu.Unlock()
		return nil
	}
	ctx, cancel := context.WithCancel(sess.Ctx)
	runner := &fullSyncRunner{cancel: cancel, done: make(chan struct{})}
	m.fullSyncJobs[id] = runner
	m.mu.Unlock()

	st := m.fullSyncState(sess, id)
	st.State, st.IncludeJunk, st.CurrentFolder, st.Phase, st.LastError = FullSyncRunning, includeJunk, "", "", ""
	st.CompletedAt = 0
	if err := m.publishFullSyncState(sess, &st); err != nil {
		m.finishFullSyncRun(sess, &st, FullSyncError, "无法保存全量同步任务")
		m.releaseFullSyncRunner(id, runner)
		return err
	}
	go m.runFullSyncLoop(ctx, sess, runner, st, fullSyncRetryDelays)
	return nil
}

func (m *Manager) releaseFullSyncRunner(id string, runner *fullSyncRunner) {
	runner.cancel()
	m.mu.Lock()
	if m.fullSyncJobs[id] == runner {
		delete(m.fullSyncJobs, id)
	}
	m.mu.Unlock()
	close(runner.done)
}

func resolveFullSyncTargetAccounts(sess *profilemgr.Session, accountID string) ([]string, error) {
	if accountID != "" {
		acc, err := accounts.GetByID(sess.DB, sess.Vault, accountID)
		if err != nil {
			return nil, err
		}
		if accounts.IsLocalArchive(acc) {
			return nil, apperr.New(apperr.CodeInvalidInput, "本地归档账户无需远端全量同步")
		}
		return []string{accountID}, nil
	}
	list, err := accounts.List(sess.DB, sess.Vault)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(list))
	for _, a := range list {
		if accounts.IsLocalArchive(a) {
			continue
		}
		ids = append(ids, a.ID)
	}
	return ids, nil
}
