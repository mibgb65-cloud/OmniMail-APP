package mcpserver

import (
	"context"
	"time"

	"omnimail/internal/profilemgr"
)

func (m *Manager) ensureExpiryLoopLocked(sess *profilemgr.Session) {
	if m.expiryCancel != nil {
		m.expiryCancel()
		m.expiryCancel = nil
	}
	if sess == nil || sess.DB == nil || sess.Ctx == nil || sess.Ctx.Err() != nil {
		return
	}
	ctx, cancel := context.WithCancel(sess.Ctx)
	m.expiryCancel = cancel
	m.bgWG.Add(1)
	go func() {
		defer m.bgWG.Done()
		m.runApprovalExpiryLoop(ctx, sess)
	}()
}

func (m *Manager) runApprovalExpiryLoop(ctx context.Context, sess *profilemgr.Session) {
	tk := time.NewTicker(5 * time.Second)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
			if ids, _ := ExpireOverdueApprovals(sess.DB, time.Now().UnixMilli()); len(ids) > 0 {
				for _, id := range ids {
					m.emitApprovalUpdated(id, "", ApprovalExpired, "")
				}
				m.emitStatusChanged()
			}
		}
	}
}

func (m *Manager) stopListener() {
	m.mu.Lock()
	m.stopListenerLocked()
	m.mu.Unlock()
}

func (m *Manager) stopListenerLocked() {
	if m.expiryCancel != nil {
		m.expiryCancel()
		m.expiryCancel = nil
	}
	m.sessions.Range(func(k, _ any) bool { m.sessions.Delete(k); return true })
	m.clientPeers.Range(func(k, _ any) bool { m.clientPeers.Delete(k); return true })
	srv, ln := m.srv, m.listener
	m.srv, m.listener, m.running, m.boundPort, m.internalOnly = nil, nil, false, 0, false
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = srv.Shutdown(ctx)
		cancel()
	} else if ln != nil {
		_ = ln.Close()
	}
}

func (m *Manager) SyncWorkspaceContext(profileID string, snapshot WorkspaceContextDTO) {
	if profileID == "" {
		return
	}
	m.workspaceCtx.Store(profileID, snapshot)
}

func (m *Manager) GetWorkspaceContext(profileID string) WorkspaceContextDTO {
	if profileID == "" {
		return WorkspaceContextDTO{Screen: "mail", ActiveFolder: "inbox"}
	}
	if v, ok := m.workspaceCtx.Load(profileID); ok {
		if snap, ok := v.(WorkspaceContextDTO); ok {
			if snap.Screen == "" {
				snap.Screen = "mail"
			}
			return snap
		}
	}
	return WorkspaceContextDTO{Screen: "mail", ActiveFolder: "inbox"}
}

func (m *Manager) SetWindowWakeCallback(fn func()) {
	m.mu.Lock()
	m.wakeWindowFn = fn
	m.mu.Unlock()
}

func (m *Manager) SetNotificationCallback(fn func(title, subtitle string)) {
	m.mu.Lock()
	m.notifyFn = fn
	m.mu.Unlock()
}

func (m *Manager) SetSyncTrigger(fn func(accountID string)) {
	m.mu.Lock()
	m.syncTriggerFn = fn
	m.mu.Unlock()
}

func (m *Manager) kickSync(accountID string) {
	m.mu.Lock()
	fn := m.syncTriggerFn
	m.mu.Unlock()
	if fn != nil {
		fn(accountID)
	}
}
