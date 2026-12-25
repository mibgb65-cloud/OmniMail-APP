package services

import (
	"context"
	"omnimail/internal/agentharness"
	"omnimail/internal/omniagent"
)

// 写入由用户点击预览中的操作触发。目标、发件身份和审批编号在本机解析。
func (s *AgentService) OmniReplyAction(ctx context.Context, profile, turn, ref, action, body string) (agentharness.OmniReply, error) {
	var empty agentharness.OmniReply
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return empty, err
	}
	if sess.Meta.ID != profile || len(turn) > 128 || len(ref) > 16 {
		return empty, omniagent.ErrScope
	}
	s.submitMu.Lock()
	defer s.submitMu.Unlock()
	switch action {
	case "save":
		if _, err = s.omni(sess).SaveReply(ctx, turn, ref, body); err != nil {
			return empty, err
		}
	case "send":
		if err = s.omni(sess).CheckSend(ctx, turn, ref); err != nil {
			return empty, err
		}
		if s.mcpMgr == nil {
			return empty, omniagent.ErrStale
		}
		if _, err = s.mcpMgr.RequestOmniSend(sess, omniagent.ActionID(turn, ref)); err != nil {
			return empty, err
		}
	case "undo":
		if s.mcpMgr == nil {
			return empty, omniagent.ErrStale
		}
		if err = s.mcpMgr.UndoOmniSend(sess, turn, omniagent.ActionID(turn, ref)); err != nil {
			return empty, err
		}
	case "status":
	default:
		return empty, omniagent.ErrStale
	}
	return omniagent.ReplyStatus(sess.DB, turn, ref)
}
