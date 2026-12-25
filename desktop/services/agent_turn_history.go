package services

import (
	"database/sql"

	"omnimail/internal/agentharness"
	"omnimail/internal/profilemgr"
)

// 每个运行中的任务只保留当前步骤的最新正文。结束时随 turnControl 一起释放。
type omniPreview struct {
	step, fragment int
	text           string
}

func (s *AgentService) GetSessionTurns(sessionID string) ([]agentharness.AgentTurnDTO, error) {
	return s.loadReconciledTurns(func(db *sql.DB) ([]agentharness.AgentTurnDTO, error) {
		return agentharness.GetSessionTurns(db, sessionID)
	})
}

func (s *AgentService) GetOmniHistory(sessionID, beforeID string) ([]agentharness.AgentTurnDTO, error) {
	return s.loadReconciledTurns(func(db *sql.DB) ([]agentharness.AgentTurnDTO, error) {
		return agentharness.GetOmniHistory(db, sessionID, beforeID)
	})
}

func (s *AgentService) loadReconciledTurns(load func(*sql.DB) ([]agentharness.AgentTurnDTO, error)) ([]agentharness.AgentTurnDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	s.submitMu.Lock()
	defer s.submitMu.Unlock()
	s.recoverLocked(sess)
	turns, err := load(sess.DB)
	if err != nil {
		return nil, err
	}
	for i := range turns {
		turn := &turns[i]
		if turn.Status != "running" {
			continue
		}
		if !s.restoreActivePreview(sess, turn) {
			// 任务可能刚在读取期间完成。只修复遗留的运行状态，不能用旧正文覆盖结果。
			if turn.Progress == nil || turn.Progress.Omni == nil {
				_, err = sess.DB.ExecContext(sess.Ctx, `UPDATE agent_turns SET status='interrupted'
					WHERE id=? AND status='running' AND NOT EXISTS (
					SELECT 1 FROM agent_automation_runs WHERE turn_id=? AND status='running')`, turn.ID, turn.ID)
				if err != nil {
					return nil, err
				}
			}
			return load(sess.DB)
		}
	}
	return turns, sess.Ctx.Err()
}

// 历史刷新和重复提交共用同一份内存预览，只能接续原会话中仍有权限的同一步骤。
func (s *AgentService) restoreActivePreview(sess *profilemgr.Session, turn *agentharness.AgentTurnDTO) bool {
	s.mu.Lock()
	control, active := s.controls[turn.ID]
	s.mu.Unlock()
	if !active || control.profileID != sess.Meta.ID || control.sessionID != turn.SessionID {
		return false
	}
	if turn.Progress == nil || turn.Progress.Omni == nil {
		return true
	}
	p, preview := turn.Progress.Omni, control.preview
	if preview.step == p.Seq && preview.fragment > p.StreamSeq && s.omni(sess).CanRestorePreview(sess.Ctx, turn.ID, p.Seq) {
		turn.Content = preview.text
		p.StreamSeq = preview.fragment
	}
	return true
}
