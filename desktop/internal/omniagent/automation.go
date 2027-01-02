package omniagent

import (
	"context"
	"encoding/json"
	"errors"
	"omnimail/internal/ai"
	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

// 后台任务只附带触发时确定的资料。用户启用时固定使用的模型及共享范围。
type Automatic struct {
	Session, Turn, User, Target, Semantic string
	Revision                              uint64
	Options                               *automation.Options
	Trial                                 bool
}

func AutomationTarget(sess *profilemgr.Session) (string, uint64, error) {
	s := config.LoadProfileSettings(sess.ProfileDir)
	cfg, err := ai.AgentProvider(sess, s)
	if err != nil {
		return "", 0, err
	}
	return target(cfg), s.OmniRevision, nil
}

// 服务地址只能来自工作空间当前配置或官方预设。只保存目标摘要和已核准的地址。
type BoundModel struct {
	Provider, BaseURL, Model, Target string
}

func TaskProvider(sess *profilemgr.Session, o automation.Options) (config.AppSettings, ai.ProviderConfig, error) {
	s := config.LoadProfileSettings(sess.ProfileDir)
	if o.Model != "" {
		s.AiModel = o.Model
	}
	if o.Provider != "" && o.Provider != s.AiProvider {
		base := config.AiPresetBaseURL(o.Provider)
		if base == "" || o.Model == "" {
			return s, ai.ProviderConfig{}, errors.New("请选择已配置的服务商和模型")
		}
		s.AiProvider, s.AiBaseURL = o.Provider, base
	}
	cfg, err := ai.AgentProvider(sess, s)
	return s, cfg, err
}

func BindAutomation(ctx context.Context, sess *profilemgr.Session, t *automation.Task) error {
	if t.Options == nil {
		var err error
		t.ModelTarget, t.ScopeVersion, err = AutomationTarget(sess)
		return err
	}
	o := *t.Options
	s, cfg, err := TaskProvider(sess, o)
	if err != nil {
		return err
	}
	if err = ai.ValidateAgentEffort(sess, cfg, o.Effort); err != nil {
		if _, err = ai.SessionModels(ctx, sess, cfg, false); err != nil {
			return err
		}
		if err = ai.ValidateAgentEffort(sess, cfg, o.Effort); err != nil {
			return err
		}
	}
	t.Options.Provider = cfg.Provider
	if o.Effort != "" && o.Model == "" {
		o.Model = cfg.Model
		t.Options.Model = cfg.Model
	}
	// 未选定模型时允许同一服务商与授权端点下的默认模型更新。
	cfg.Model = o.Model
	b := BoundModel{cfg.Provider, cfg.BaseURL, o.Model, target(cfg)}
	data, err := json.Marshal(b)
	t.ModelTarget, t.ScopeVersion = string(data), s.AutomationRevision
	return err
}

func (b *BoundModel) apply(s config.AppSettings) config.AppSettings {
	if b == nil {
		return s
	}
	s.AiProvider, s.AiBaseURL = b.Provider, b.BaseURL
	if b.Model != "" {
		s.AiModel = b.Model
	}
	s.OmniRevision = s.AutomationRevision
	return s
}

func resolveAutomatic(sess *profilemgr.Session, s config.AppSettings, j *Automatic) (*BoundModel, config.AppSettings, error) {
	if j == nil || j.Options == nil {
		return nil, s, nil
	}
	var b BoundModel
	if json.Unmarshal([]byte(j.Target), &b) != nil || b.Model != j.Options.Model || b.Provider != j.Options.Provider || b.Model == "" && (s.AiProvider != b.Provider || config.AiPresetBaseURL(b.Provider) == "" && s.AiBaseURL != b.BaseURL) {
		return nil, s, ErrScope
	}
	s = b.apply(s)
	cfg, err := ai.AgentProvider(sess, s)
	if err != nil {
		return nil, s, err
	}
	cfg.Model = b.Model
	if target(cfg) != b.Target {
		return nil, s, ErrScope
	}
	return &b, s, nil
}
