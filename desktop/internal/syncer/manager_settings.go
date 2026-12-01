package syncer

import (
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

func (m *Manager) OnSettingsChanged(sess *profilemgr.Session, next config.AppSettings) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if sess == nil || m.sess != sess {
		return
	}
	if proxy := profileProxySettings(next); proxy != m.proxySettings {
		m.proxySettings = proxy
		// IMAP IDLE 和 JMAP Push 可能长期持有旧路由连接，变更代理后重新建立。
		for id, worker := range m.workers {
			worker.cancel()
			delete(m.workers, id)
			go m.restartWorkerAfterStop(sess, id, worker)
		}
	}
	if next.SyncIntervalMinutes > 0 && next.SyncIntervalMinutes != m.pollMinutes {
		m.pollMinutes = next.SyncIntervalMinutes
		m.restartTimersUnlocked()
	}
}

func (m *Manager) restartWorkerAfterStop(sess *profilemgr.Session, id string, worker *SyncWorker) {
	worker.Stop()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sess == sess && m.workers[id] == nil && sess.Ctx.Err() == nil {
		var exists int
		if sess.DB.QueryRow(`SELECT 1 FROM accounts WHERE id=?`, id).Scan(&exists) == nil {
			m.workers[id] = newSyncWorker(sess.Ctx, sess, id, m.tm, m.bus, m.hooks)
		}
	}
}

func profileProxySettings(s config.AppSettings) [3]string {
	return [3]string{s.ProxyMode, s.ProxyProtocol, s.ProxyAddress}
}
