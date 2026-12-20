package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
)

func (s *AgentService) ListCodexSkills(ctx context.Context) ([]agentharness.SkillMetaDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	drv, ok := s.drivers["codex"].(*agentharness.CodexDriver)
	if !ok {
		return nil, agentharness.ErrMissingExecutable
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	return drv.ListSkills(ctx, settings.AgentCredentialMode, sess.ProfileDir, settings.AgentKnowledgeDir)
}

func (s *AgentService) SetCodexSkillEnabled(ctx context.Context, id string, enabled bool) error {
	if !strings.HasPrefix(id, "codex:") || len(id) > 134 || strings.ContainsAny(id, "/\\ \t\r\n$") {
		return errors.New("无效的技能名称")
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	drv, ok := s.drivers["codex"].(*agentharness.CodexDriver)
	if !ok {
		return agentharness.ErrMissingExecutable
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	return drv.SetSkillEnabled(ctx, settings.AgentCredentialMode, sess.ProfileDir, settings.AgentKnowledgeDir, id, enabled)
}

func (s *AgentService) ManageCodexSession(ctx context.Context, id, action string) (agentharness.AgentSessionDTO, error) {
	var empty agentharness.AgentSessionDTO
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return empty, err
	}
	id = strings.TrimSpace(id)
	s.submitMu.Lock()
	if s.sessionBusy(id) || s.maintenance[id] {
		s.submitMu.Unlock()
		return empty, errors.New("该会话正在执行任务")
	}
	s.maintenance[id] = true
	s.submitMu.Unlock()
	defer func() { s.submitMu.Lock(); delete(s.maintenance, id); s.submitMu.Unlock() }()
	current, err := agentharness.GetSession(sess.DB, id)
	if err != nil {
		return empty, err
	}
	drv, ok := s.drivers["codex"].(*agentharness.CodexDriver)
	if !ok || current.Engine != "codex" || current.RemoteSessionID == "" {
		return empty, errors.New("请先完成一次 Codex 对话")
	}
	if current.Archived != (action == "restore") {
		return empty, errors.New("当前会话状态已改变，请重新加载")
	}
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	remote, err := drv.MaintainThread(ctx, agentharness.TurnRequest{RemoteSessionID: current.RemoteSessionID, ProfileDir: sess.ProfileDir, CredentialMode: cfg.AgentCredentialMode, KnowledgeDir: cfg.AgentKnowledgeDir}, action)
	if err != nil {
		return empty, err
	}
	if action == "fork" {
		return agentharness.ForkSession(sess.DB, current, remote, cfg.AgentKnowledgeDir)
	}
	if action == "archive" || action == "restore" {
		current.Archived = action == "archive"
		if err := agentharness.SetSessionArchived(sess.DB, id, current.Archived); err != nil {
			return empty, err
		}
		s.clearSessionGrants(sess.Meta.ID, id)
	}
	return current, nil
}
