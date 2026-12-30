package services

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"omnimail/internal/events"
)

func (k *serviceTurnSink) setAutomationWaiting(waiting bool) {
	if !k.background || k.db == nil || k.svc == nil {
		return
	}
	from, to := "running", "waiting_permission"
	if !waiting {
		from, to = "waiting_permission", "running"
	}
	res, err := k.db.Exec(`UPDATE agent_automation_runs SET status=? WHERE turn_id=? AND status=?`, to, k.turnID, from)
	if err != nil {
		return
	}
	if n, _ := res.RowsAffected(); n == 0 || k.svc.bus == nil {
		return
	}
	k.svc.bus.Emit(events.AgentAutomation, map[string]string{
		"profileId": k.profileID, "status": to, "turnId": k.turnID, "sessionId": k.sessionID,
	})
}

func (s *AgentService) hasSessionGrant(profileID, sessionID, toolName string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessionGrants[sessionGrantKey(profileID, sessionID, toolName)]
}

func (s *AgentService) clearSessionGrants(profileID, sessionID string) {
	prefix := profileID + "\x00" + sessionID + "\x00"
	s.mu.Lock()
	for k := range s.sessionGrants {
		if strings.HasPrefix(k, prefix) {
			delete(s.sessionGrants, k)
		}
	}
	s.mu.Unlock()
}

func sessionGrantKey(profileID, sessionID, toolName string) string {
	return profileID + "\x00" + sessionID + "\x00" + strings.ToLower(strings.TrimSpace(toolName))
}

func newPermRequestID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "aperm-" + hex.EncodeToString(b[:])
}
