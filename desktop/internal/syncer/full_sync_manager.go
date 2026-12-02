package syncer

import (
	"context"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

const (
	fullSyncBatchLimit     = 60
	fullSyncMaxConcurrency = 2
	fullSyncBatchPause     = 350 * time.Millisecond
)

type fullSyncRunner struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type fullSyncBatchFunc func(
	ctx context.Context, sess *profilemgr.Session, mb backfillMailboxRow,
	limit int, cli **imapclient.Client, reconnect *imapReconnectFunc,
) (int, error)

func (m *Manager) activeSession() (*profilemgr.Session, error) {
	m.mu.Lock()
	sess := m.sess
	m.mu.Unlock()
	if sess == nil {
		return nil, apperr.New(apperr.CodeInternal, "当前工作空间尚未就绪")
	}
	return sess, nil
}

func (m *Manager) GetFullSyncStates() ([]FullSyncStateDTO, error) {
	sess, err := m.activeSession()
	if err != nil {
		return nil, err
	}
	return listFullSyncStates(sess.DB)
}

func (m *Manager) StartFullHistorySync(accountID string, includeJunk bool) ([]FullSyncStateDTO, error) {
	sess, err := m.activeSession()
	if err != nil {
		return nil, err
	}
	targets, err := resolveFullSyncTargetAccounts(sess, strings.TrimSpace(accountID))
	if err != nil {
		return nil, err
	}
	for _, id := range targets {
		m.launchFullSyncForAccount(sess, id, includeJunk)
	}
	return listFullSyncStates(sess.DB)
}

func (m *Manager) PauseFullHistorySync(accountID string) ([]FullSyncStateDTO, error) {
	return m.stopFullHistorySync(accountID, FullSyncPaused)
}

func (m *Manager) CancelFullHistorySync(accountID string) ([]FullSyncStateDTO, error) {
	return m.stopFullHistorySync(accountID, FullSyncIdle)
}

func (m *Manager) stopFullHistorySync(accountID, nextState string) ([]FullSyncStateDTO, error) {
	sess, err := m.activeSession()
	if err != nil {
		return nil, err
	}
	accID := strings.TrimSpace(accountID)
	m.mu.Lock()
	var stopList []*fullSyncRunner
	var targetIDs []string
	for id, r := range m.fullSyncJobs {
		if accID == "" || id == accID {
			r.cancel()
			delete(m.fullSyncJobs, id)
			stopList, targetIDs = append(stopList, r), append(targetIDs, id)
		}
	}
	m.mu.Unlock()
	for _, r := range stopList {
		<-r.done
	}
	if len(targetIDs) == 0 && accID != "" {
		targetIDs = []string{accID}
	} else if len(targetIDs) == 0 {
		states, _ := listFullSyncStates(sess.DB)
		for _, st := range states {
			if st.State == FullSyncRunning || st.State == FullSyncPaused || st.State == FullSyncError {
				targetIDs = append(targetIDs, st.AccountID)
			}
		}
	}
	now := time.Now().UnixMilli()
	for _, id := range targetIDs {
		cur := loadAccountFullSyncState(sess.DB, id)
		cur.State, cur.CurrentFolder, cur.LastError, cur.UpdatedAt = nextState, "", "", now
		if nextState == FullSyncIdle {
			cur.FetchedCount, cur.StartedAt, cur.CompletedAt = 0, 0, 0
		}
		saveFullSyncJob(sess.DB, cur)
		m.emitFullSyncState(sess, id)
	}
	return listFullSyncStates(sess.DB)
}

func (m *Manager) resumePersistedFullSyncs(sess *profilemgr.Session) {
	rows, err := sess.DB.Query(`SELECT account_id, include_junk FROM full_sync_jobs WHERE state = ?`, FullSyncRunning)
	if err != nil {
		return
	}
	defer rows.Close()
	var ids []string
	var junk []bool
	for rows.Next() {
		var id string
		var jnk int
		if rows.Scan(&id, &jnk) == nil && id != "" {
			ids, junk = append(ids, id), append(junk, jnk != 0)
		}
	}
	for i, id := range ids {
		m.launchFullSyncForAccount(sess, id, junk[i])
	}
}

func (m *Manager) stopAllFullSyncUnlocked() {
	for id, r := range m.fullSyncJobs {
		r.cancel()
		delete(m.fullSyncJobs, id)
	}
}

func (m *Manager) launchFullSyncForAccount(sess *profilemgr.Session, accountID string, includeJunk bool) {
	m.mu.Lock()
	if m.sess != sess || sess == nil {
		m.mu.Unlock()
		return
	}
	if m.fullSyncJobs == nil {
		m.fullSyncJobs, m.fullSyncSem = make(map[string]*fullSyncRunner), make(chan struct{}, fullSyncMaxConcurrency)
	}
	if _, running := m.fullSyncJobs[accountID]; running {
		m.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(sess.Ctx)
	runner := &fullSyncRunner{cancel: cancel, done: make(chan struct{})}
	m.fullSyncJobs[accountID] = runner
	m.mu.Unlock()

	now := time.Now().UnixMilli()
	cur := loadAccountFullSyncState(sess.DB, accountID)
	cur.State, cur.IncludeJunk, cur.LastError, cur.UpdatedAt, cur.CompletedAt = FullSyncRunning, includeJunk, "", now, 0
	if cur.StartedAt == 0 {
		cur.StartedAt = now
	}
	saveFullSyncJob(sess.DB, cur)
	m.emitFullSyncState(sess, accountID)
	go m.runFullSyncLoop(ctx, sess, accountID, includeJunk, runner)
}

func resolveFullSyncTargetAccounts(sess *profilemgr.Session, accountID string) ([]string, error) {
	if accountID != "" {
		_, err := accounts.GetByID(sess.DB, sess.Vault, accountID)
		return []string{accountID}, err
	}
	list, err := accounts.List(sess.DB, sess.Vault)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(list))
	for _, a := range list {
		ids = append(ids, a.ID)
	}
	return ids, nil
}

func (m *Manager) emitFullSyncState(sess *profilemgr.Session, accountID string) {
	if m.bus != nil && sess != nil {
		m.bus.Emit(events.SyncFullProgress, loadAccountFullSyncState(sess.DB, accountID).toEventPayload())
	}
}

func (m *Manager) emitFullSyncDelta(sess *profilemgr.Session, accountID string) {
	if m.bus != nil && sess != nil {
		counts, _ := search.GetFolderCounts(sess.DB, "")
		m.bus.Emit(events.MailDelta, events.MailDeltaPayload{AccountID: accountID, FolderCounts: counts.Counts})
	}
}
