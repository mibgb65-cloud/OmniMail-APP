package services

import (
	"time"

	"omnimail/internal/config"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

func (s *AgentService) cancelWaitingOmni(id string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	if _, err = omniagent.Load(sess.DB, id); err != nil {
		return nil
	}
	return s.omni(sess).Cancel(id)
}

func (s *AgentService) recheckOmni(sess *profilemgr.Session) {
	if sess == nil || sess.Ctx.Err() != nil {
		return
	}
	s.submitMu.Lock()
	defer s.submitMu.Unlock()
	rt := s.omni(sess)
	ids, err := rt.Revoked(sess.Ctx)
	if err != nil {
		return
	}
	for _, id := range ids {
		s.mu.Lock()
		cancel := s.turnCancels[id]
		s.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		_ = rt.Cancel(id)
	}
	if !config.LoadProfileSettings(sess.ProfileDir).AiEnabled {
		_, _ = sess.DB.ExecContext(sess.Ctx, `UPDATE mcp_send_approvals SET state='rejected',resolved_at=? WHERE state='pending_approval' AND id IN (SELECT approval_id FROM omni_actions)`, time.Now().UnixMilli())
	}
}

func (s *AgentService) watchOmni(sess *profilemgr.Session) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for sess.Ctx.Err() == nil {
		s.omni(sess).Expire(sess.Ctx)
		select {
		case <-sess.Ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
