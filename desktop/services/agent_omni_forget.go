package services

import (
	"context"
	"database/sql"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/events"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

func AttachAgentMemory(service *AiService, agents *AgentService) {
	service.agents = agents
}

func (s *AgentService) clearMailChat(ctx context.Context, gateway *ai.Gateway, sess *profilemgr.Session, mailID string) error {
	s.submitMu.Lock()
	defer s.submitMu.Unlock()
	var affected []*omniagent.Run
	err := gateway.ClearMailChatWith(ctx, sess, mailID, func(tx *sql.Tx, id string) error {
		var err error
		affected, err = omniagent.ForgetChat(tx, id)
		return err
	})
	if err != nil {
		return err
	}
	rt := s.omni(sess)
	for _, r := range affected {
		if sess.Ctx.Err() != nil {
			break
		}
		if r.HadEnded {
			// 分页外的旧消息只失效记忆和操作卡，避免把原文当成新答复重播。
			s.bus.Emit(events.AgentTurnDelta, events.AgentTurnDeltaPayload{
				ProfileID: sess.Meta.ID, SessionID: r.Session, TurnID: r.ID, Engine: "omni",
				Status: r.Status, Progress: agentharness.CodexProgress{Omni: &r.Progress},
			})
			continue
		}
		s.mu.Lock()
		cancel := s.turnCancels[r.ID]
		s.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		var content string
		if sess.DB.QueryRowContext(sess.Ctx, `SELECT content FROM agent_turns WHERE id=?`, r.ID).Scan(&content) == nil {
			rt.Notify(r, content)
		}
	}
	return nil
}
