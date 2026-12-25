package syncer

import (
	"sort"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

func (m *Manager) WorkerSnapshots() []WorkerSnapshot {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	workers := make([]*SyncWorker, 0, len(m.workers))
	for _, w := range m.workers {
		workers = append(workers, w)
	}
	m.mu.Unlock()

	out := make([]WorkerSnapshot, 0, len(workers))
	for _, w := range workers {
		out = append(out, w.Snapshot())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AccountID < out[j].AccountID })
	return out
}

func (m *Manager) ReconnectSync(accountID string) error {
	m.mu.Lock()
	sess := m.sess
	if sess == nil {
		m.mu.Unlock()
		return nil
	}
	var targets []string
	if accountID != "" {
		targets = []string{accountID}
	} else {
		for id := range m.workers {
			targets = append(targets, id)
		}
	}
	stopped := make(map[string]*SyncWorker, len(targets))
	for _, id := range targets {
		if w, ok := m.workers[id]; ok {
			w.cancel()
			delete(m.workers, id)
			m.restarting[id] = true
			stopped[id] = w
		}
	}
	m.mu.Unlock()

	for _, id := range targets {
		if w := stopped[id]; w != nil {
			go m.restartWorkerAfterStop(sess, id, w)
		} else {
			m.StartAccount(id)
		}
	}
	go m.restartFullSyncForAccounts(sess, targets)
	return nil
}

func (m *Manager) OnSettingsChanged(sess *profilemgr.Session, next config.AppSettings) {
	m.mu.Lock()
	if sess == nil || m.sess != sess {
		m.mu.Unlock()
		return
	}
	proxyChanged := false
	if proxy := profileProxySettings(next); proxy != m.proxySettings {
		m.proxySettings = proxy
		proxyChanged = true
	}
	if next.SyncIntervalMinutes > 0 && next.SyncIntervalMinutes != m.pollMinutes {
		m.pollMinutes = next.SyncIntervalMinutes
		m.restartTimersUnlocked()
	}
	offlineChanged := next.OfflineRetentionDays != m.offlineDays && config.IsValidOfflineRetentionDays(next.OfflineRetentionDays)
	if offlineChanged {
		m.offlineDays = next.OfflineRetentionDays
	}
	m.mu.Unlock()

	if proxyChanged {
		accounts.RevokeInheritedProxies(sess.DB)
		if ids, err := accounts.InheritedAccountIDs(sess.DB); err == nil {
			for _, id := range ids {
				_ = m.ReconnectSync(id)
			}
		}
	}
	if offlineChanged {
		_, _ = sess.DB.Exec(`UPDATE accounts SET offline_window_days = ?`, next.OfflineRetentionDays)
		if next.OfflineRetentionDays == 0 {
			_, _ = m.StartFullHistorySync("", false)
		}
	}
}

func (m *Manager) restartWorkerAfterStop(sess *profilemgr.Session, id string, worker *SyncWorker) {
	worker.Stop()
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.restarting[id] {
		return
	}
	delete(m.restarting, id)
	if m.sess == sess && m.workers[id] == nil && sess.Ctx.Err() == nil {
		var exists int
		if sess.DB.QueryRow(`SELECT 1 FROM accounts WHERE id=?`, id).Scan(&exists) == nil {
			m.workers[id] = newSyncWorker(sess.Ctx, sess, id, m.tm, m.bus, m.hooks, m.syncSem, m.inboxSem)
		}
	}
}

func (m *Manager) notifyTrayUnread() {
	m.mu.Lock()
	sess := m.sess
	cb := m.onUnreadSync
	m.mu.Unlock()
	if sess == nil || cb == nil {
		return
	}
	counts, err := search.GetFolderCounts(sess.DB, "")
	if err == nil {
		cb(counts.Counts["inbox"])
	}
}

func (m *Manager) RefreshUnreadCount() { m.notifyTrayUnread() }

func profileProxySettings(s config.AppSettings) [3]string {
	return [3]string{s.ProxyMode, s.ProxyProtocol, s.ProxyAddress}
}
