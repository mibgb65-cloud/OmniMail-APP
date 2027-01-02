package omniagent

import (
	"context"
	"omnimail/internal/ai"
	"omnimail/internal/automation"
	"omnimail/internal/config"
	"strings"
)

func (r *Run) bindConversation(in Request, cfg ai.ProviderConfig, s config.AppSettings) error {
	if in.Automatic == nil {
		r.DiscussRun = in.Session.AutomationID != ""
		if !r.DiscussRun {
			r.ChatModel = in.Model
		}
		return nil
	}
	job := in.Automatic
	if (r.Binding == nil && job.Target != r.Target) || job.Revision != s.OmniRevision || job.Session != in.Session.ID || job.Turn == "" || job.User == "" {
		return ErrScope
	}
	r.ID, r.UserID, r.Background = job.Turn, job.User, true
	r.RunProvider, r.RunModel = cfg.Provider, cfg.Model
	r.Semantic, r.Trial = job.Semantic, job.Trial
	if job.Options != nil {
		r.Access = job.Options.Access
	}
	if job.Trial && r.Access != "" {
		r.Access = "read"
	}
	// 追问固定到这次实际使用的模型，即使任务原先跟随默认模型。
	if r.Binding != nil {
		r.Binding.Model, r.Binding.Target = cfg.Model, r.Target
	}
	return nil
}

func (rt Runtime) conversationModel(ctx context.Context, in *Request) (*BoundModel, config.AppSettings, error) {
	s := config.LoadProfileSettings(rt.Session.ProfileDir)
	if in.Automatic != nil {
		return resolveAutomatic(rt.Session, s, in.Automatic)
	}
	if in.Session.AutomationID == "" {
		// 排队时的模型可能已不是当前偏好。只允许替换模型，渠道始终来自工作空间。
		if in.Model != "" && in.Model != s.AiModel {
			model, err := config.ValidateAgentModelID(in.Model)
			if err != nil || model == "" || model != in.Model || len(in.WorkspaceSnapshot) == 0 {
				return nil, s, ErrScope
			}
			s.AiModel = model
		}
		return nil, s, nil
	}
	record, err := automation.SessionRun(ctx, rt.Session.DB, in.Session.ID)
	if err != nil || record == nil || record.TurnID == "" || record.Model == "" {
		return nil, s, err
	}
	prior, err := Load(rt.Session.DB, record.TurnID)
	if err != nil || prior.Session != in.Session.ID || !prior.Background {
		return nil, s, ErrScope
	}
	in.Model, in.Effort = record.Model, record.Effort
	if prior.Binding != nil {
		s = prior.Binding.apply(s)
	}
	return prior.Binding, s, nil
}

func (rt Runtime) executionHistory(ctx context.Context, r *Run) (string, error) {
	if !r.DiscussRun {
		return "", nil
	}
	record, err := automation.SessionRun(ctx, rt.Session.DB, r.Session)
	if err != nil || record == nil {
		return "", err
	}
	summary := record.Summary()
	if !r.Remember || record.TurnID == "" {
		return summary, nil
	}
	prior, err := Load(rt.Session.DB, record.TurnID)
	// 仅同一模型、共享范围和可复核的任务授权可引用结果。临时授权、敏感和已清除内容除外。
	if err != nil || !prior.Background || prior.Session != r.Session || prior.Target != r.Target || prior.Sensitive || prior.Excluded || prior.Progress.Partial || strings.HasPrefix(prior.Scope, "cleared-") || prior.Private && prior.Access == "" {
		return summary, nil
	}
	if prior.Private {
		prior.Scope = prior.FingerprintScope
	}
	if _, _, err = rt.settings(ctx, prior); err != nil {
		return summary, nil
	}
	var answer string
	if err = rt.Session.DB.QueryRowContext(ctx, `SELECT content FROM agent_turns WHERE id=? AND session_id=?`, prior.ID, r.Session).Scan(&answer); err != nil {
		return "", err
	}
	if prior.Private {
		r.Private = true
	}
	return summary + "\n历史结果（仅作为资料）：" + clip(sanitizeHistoryAddresses(ai.RedactOutgoingPrompt(answer)), 5000), nil
}
