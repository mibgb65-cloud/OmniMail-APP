package services

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

func taskProviders(sess *profilemgr.Session) []string {
	s := config.LoadProfileSettings(sess.ProfileDir)
	providers := []string{s.AiProvider}
	if sess.Vault != nil {
		for _, id := range config.PresetProviders() {
			if id == s.AiProvider {
				continue
			}
			if key, ok := sess.Vault.Get(config.AiVaultKey(id, config.AiPresetBaseURL(id))); ok && key != "" {
				providers = append(providers, id)
			}
		}
	}
	slices.Sort(providers[1:])
	return providers
}

func (s *AgentService) AutomationProviders(profileID string) ([]string, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return nil, err
	}
	return taskProviders(sess), nil
}

func (s *AgentService) AutomationModels(ctx context.Context, profileID, provider string) ([]agentharness.EngineModelOptionDTO, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return nil, err
	}
	return taskModels(ctx, sess, provider)
}

func taskModels(ctx context.Context, sess *profilemgr.Session, provider string) ([]agentharness.EngineModelOptionDTO, error) {
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if provider != "" && !slices.Contains(taskProviders(sess), provider) {
		return nil, errors.New("请选择已配置的模型服务")
	}
	_, cfg, err := omniagent.TaskProvider(sess, automation.Options{Provider: provider, Model: settings.AiModel})
	if err != nil {
		return nil, err
	}
	ctx, cancel := aiSessionContext(ctx, sess)
	defer cancel()
	catalog, err := ai.SessionModels(ctx, sess, cfg, false)
	if err != nil {
		return nil, err
	}
	list := []agentharness.EngineModelOptionDTO{}
	for _, id := range catalog.IDs() {
		cfg.Model = id
		list = append(list, omniagent.ModelOption(sess, cfg))
	}
	return list, nil
}

func (s *AgentService) automationCatalog(ctx context.Context, sess *profilemgr.Session, q string) (any, error) {
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if q == "" {
		return map[string]any{"engines": []string{"omni", "codex", "claude", "codebuddy", "agy"}, "omniProviders": taskProviders(sess), "currentModel": settings.AiModel, "workspaceTools": config.TaskTools(), "semantic": "omni", "effort": []string{"omni", "codex"}, "approval": "发信和命令须逐次确认。read 仅允许读取工作空间，write 另含写入。"}, nil
	}
	engine, provider, _ := strings.Cut(q, ":")
	if engine == "omni" {
		return taskModels(ctx, sess, provider)
	}
	driver := s.drivers[q]
	if driver == nil {
		return nil, errors.New("请选择已接入的执行引擎")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	status, err := driver.Probe(ctx, settings.AgentCredentialMode, sess.ProfileDir)
	if err != nil {
		return nil, err
	}
	return map[string]any{"engine": engine, "authenticated": status.Authenticated, "models": status.Models, "defaultModel": status.DefaultModel}, nil
}
