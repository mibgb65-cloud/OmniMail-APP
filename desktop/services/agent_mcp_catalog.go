package services

import (
	"context"
	"errors"
	"omnimail/internal/agentharness"
	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
	"time"
)

func (s *AgentService) ListMailMcpTools() ([]mcpserver.AgentToolInfo, error) {
	if _, err := s.mgr.ActiveSession(); err != nil {
		return nil, err
	}
	if s.mcpMgr == nil {
		return nil, errors.New("邮件工具暂不可用")
	}
	return s.mcpMgr.PermissionTools(), nil
}

func (s *AgentService) ListCodexMcpServers(ctx context.Context, turnID string) ([]agentharness.McpServerInfo, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	wait := 8 * time.Second
	if turnID == "" {
		wait = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	if turnID != "" {
		s.mu.Lock()
		control := s.controls[turnID]
		s.mu.Unlock()
		if control.profileID != sess.Meta.ID || control.catalog == nil || control.wait != nil {
			return nil, errors.New("当前任务暂时无法读取工具目录")
		}
		return control.catalog(ctx)
	}
	drv, ok := s.drivers["codex"].(*agentharness.CodexDriver)
	if !ok {
		return nil, agentharness.ErrMissingExecutable
	}
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	return drv.ListMcpServers(ctx, cfg.AgentCredentialMode, sess.ProfileDir, cfg.AgentKnowledgeDir)
}
