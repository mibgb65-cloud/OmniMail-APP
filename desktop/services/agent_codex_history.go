package services

import (
	"context"
	"errors"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
)

// 界面仅提交本地会话 ID，原生线程 ID 始终从当前空间查询。
func (s *AgentService) GetCodexHistory(ctx context.Context, id, cursor string) (agentharness.CodexHistoryPage, error) {
	var empty agentharness.CodexHistoryPage
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return empty, err
	}
	if id == "" || len(id) > 160 {
		return empty, errors.New("会话标识无效")
	}
	local, err := agentharness.GetSession(sess.DB, id)
	if err != nil {
		return empty, err
	}
	drv, ok := s.drivers["codex"].(*agentharness.CodexDriver)
	if !ok || local.Engine != "codex" || local.RemoteSessionID == "" {
		return empty, errors.New("当前会话没有 Codex 记录")
	}
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	return drv.History(ctx, agentharness.TurnRequest{ProfileDir: sess.ProfileDir, CredentialMode: cfg.AgentCredentialMode, KnowledgeDir: cfg.AgentKnowledgeDir, RemoteSessionID: local.RemoteSessionID}, cursor)
}

func (s *AgentService) GetCodexQuota(ctx context.Context) ([]agentharness.QuotaWindow, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	drv, ok := s.drivers["codex"].(*agentharness.CodexDriver)
	if !ok {
		return nil, agentharness.ErrMissingExecutable
	}
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	return drv.Quota(ctx, cfg.AgentCredentialMode, sess.ProfileDir)
}
