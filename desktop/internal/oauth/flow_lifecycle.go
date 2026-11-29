package oauth

import (
	"context"
	"time"
)

func stopPendingFlow(pf *pendingFlow) {
	pf.cancel()
	shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pf.server.Shutdown(shutCtx); err != nil {
		_ = pf.listener.Close()
		_ = pf.server.Close()
	}
}

func (m *Manager) evictProviderFlowsLocked(provider string) []*pendingFlow {
	var stale []*pendingFlow
	for id, pf := range m.flows {
		if pf.provider == provider {
			stale = append(stale, pf)
			delete(m.flows, id)
		}
	}
	return stale
}

func (m *Manager) cancelProviderFlows(provider string) {
	m.mu.Lock()
	stale := m.evictProviderFlowsLocked(provider)
	m.mu.Unlock()
	for _, pf := range stale {
		stopPendingFlow(pf)
	}
}

func (m *Manager) CancelFlow(flowID string) error {
	m.mu.Lock()
	pf, ok := m.flows[flowID]
	if ok {
		delete(m.flows, flowID)
	}
	m.mu.Unlock()
	if ok {
		stopPendingFlow(pf)
	}
	return nil
}
