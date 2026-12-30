package services

import (
	"context"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
)

// 模型发现独立于侧栏和本机引擎启动，慢网关不会阻塞按默认设置提问。
func (s *AgentService) GetOmniModelOptions(ctx context.Context, profileID string) (agentharness.EngineModelOptionDTO, error) {
	var empty agentharness.EngineModelOptionDTO
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return empty, err
	}
	if profileID != sess.Meta.ID {
		return empty, omniagent.ErrStale
	}
	cfg, err := ai.AgentProvider(sess, config.LoadProfileSettings(sess.ProfileDir))
	if err != nil {
		return empty, err
	}
	ctx, cancel := aiSessionContext(ctx, sess)
	defer cancel()
	if _, err := ai.SessionModels(ctx, sess, cfg, false); err != nil {
		return empty, err
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	return omniagent.ModelOption(sess, cfg), nil
}
