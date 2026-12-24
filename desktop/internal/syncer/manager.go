package syncer

import (
	"context"
	"sync"

	"omnimail/internal/accounts"
	"omnimail/internal/chatview"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

const maxConcurrentAccountSyncs = 4

type Manager struct {
	mu                sync.Mutex
	sess              *profilemgr.Session
	tm                *oauth.TokenManager
	bus               *events.Bus
	hooks             PipelineHooks
	workers           map[string]*SyncWorker
	restarting        map[string]bool
	backfillLocks     map[string]*backfillLock
	fullSyncControl   sync.Mutex
	fullSyncJobs      map[string]*fullSyncRunner
	fullSyncSnapshots map[string]FullSyncStateDTO
	fullSyncSem       chan struct{}
	fullSyncBatchHook fullSyncBatchFunc
	diskFreeProbe     func(dir string) uint64
	syncSem           chan struct{}
	inboxSem          chan struct{}
	pollCancel        context.CancelFunc
	pollMinutes       int
	offlineDays       int
	proxySettings     [3]string
	onUnreadSync      func(unread int)
}

func NewManager(tm *oauth.TokenManager, bus *events.Bus) *Manager {
	if tm == nil {
		tm = oauth.NewTokenManager()
	}
	return &Manager{
		tm:            tm,
		bus:           bus,
		workers:       make(map[string]*SyncWorker),
		restarting:    make(map[string]bool),
		backfillLocks: make(map[string]*backfillLock),
		fullSyncJobs:  make(map[string]*fullSyncRunner),
		fullSyncSem:   make(chan struct{}, fullSyncMaxConcurrency),
		syncSem:       make(chan struct{}, maxConcurrentAccountSyncs-1),
		inboxSem:      make(chan struct{}, 1),
		pollMinutes:   5,
		offlineDays:   90,
	}
}

func (m *Manager) SetPipelineHooks(h PipelineHooks) {
	m.mu.Lock()
	m.hooks = h
	m.mu.Unlock()
}

func (m *Manager) SetUnreadCallback(fn func(int)) {
	m.mu.Lock()
	m.onUnreadSync = fn
	m.mu.Unlock()
}

func (m *Manager) OnSessionOpened(sess *profilemgr.Session) {
	m.mu.Lock()
	m.stopAllUnlocked()
	m.sess = sess
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	m.proxySettings = profileProxySettings(cfg)
	m.offlineDays = cfg.OfflineRetentionDays
	if cfg.SyncIntervalMinutes > 0 {
		m.pollMinutes = cfg.SyncIntervalMinutes
	}
	m.restartTimersUnlocked()
	m.mu.Unlock()

	_, _ = sess.DB.Exec(`UPDATE accounts SET status='connected' WHERE status='syncing'`)
	if list, err := accounts.List(sess.DB, sess.Vault); err == nil {
		for _, acc := range list {
			m.StartAccount(acc.ID)
		}
	}
	m.resumePersistedFullSyncs(sess)
	chatview.StartDigestBackfill(sess.Ctx, sess.DB)
	m.notifyTrayUnread()
}

func (m *Manager) OnSessionClosing(sess *profilemgr.Session) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sess != nil && m.sess.Meta.ID == sess.Meta.ID {
		m.stopAllUnlocked()
		m.sess = nil
	}
}

func (m *Manager) StartAccount(accountID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sess == nil || accountID == "" || m.restarting[accountID] {
		return
	}
	if accounts.IsLocalArchiveByID(m.sess.DB, accountID) {
		return
	}
	if _, exists := m.workers[accountID]; exists {
		return
	}
	m.workers[accountID] = newSyncWorker(m.sess.Ctx, m.sess, accountID, m.tm, m.bus, m.hooks, m.syncSem, m.inboxSem)
}

func (m *Manager) StopAccount(accountID string) {
	m.mu.Lock()
	delete(m.restarting, accountID)
	w, ok := m.workers[accountID]
	if ok {
		delete(m.workers, accountID)
	}
	r, hasFull := m.fullSyncJobs[accountID]
	if hasFull {
		r.cancel()
	}
	delete(m.fullSyncSnapshots, accountID)
	m.mu.Unlock()
	if ok && w != nil {
		w.Stop()
	}
	if hasFull && r != nil {
		<-r.done
		m.mu.Lock()
		delete(m.fullSyncSnapshots, accountID)
		m.mu.Unlock()
	}
}

func (m *Manager) TriggerSync(accountID string) error {
	return m.triggerSyncWithSource(accountID, "manual")
}

func (m *Manager) triggerSyncWithSource(accountID, source string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sess == nil {
		return nil
	}
	if accountID != "" {
		if m.restarting[accountID] || accounts.IsLocalArchiveByID(m.sess.DB, accountID) {
			return nil
		}
		if w, ok := m.workers[accountID]; ok {
			w.TriggerWithSource(source)
		} else {
			m.workers[accountID] = newSyncWorker(m.sess.Ctx, m.sess, accountID, m.tm, m.bus, m.hooks, m.syncSem, m.inboxSem)
		}
		return nil
	}
	for _, w := range m.workers {
		w.TriggerWithSource(source)
	}
	return nil
}

func (m *Manager) stopAllUnlocked() {
	if m.pollCancel != nil {
		m.pollCancel()
		m.pollCancel = nil
	}
	clear(m.restarting)
	m.stopAllFullSyncUnlocked()
	for id, w := range m.workers {
		delete(m.workers, id)
		go w.Stop()
	}
}
