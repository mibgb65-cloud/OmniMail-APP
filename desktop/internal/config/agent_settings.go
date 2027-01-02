package config

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

const (
	AgentEngineOmni      = "omni"
	AgentEngineCodex     = "codex"
	AgentEngineClaude    = "claude"
	AgentEngineAgy       = "agy"
	AgentEngineCodebuddy = "codebuddy"

	AgentCredentialReuseLocal = "reuse_local"
	AgentCredentialIsolated   = "isolated"
)

func IsValidCliAgentEngine(v string) bool {
	switch strings.TrimSpace(v) {
	case AgentEngineCodex, AgentEngineClaude, AgentEngineAgy, AgentEngineCodebuddy:
		return true
	default:
		return false
	}
}

func IsValidAgentEngine(v string) bool {
	return strings.TrimSpace(v) == AgentEngineOmni || IsValidCliAgentEngine(v)
}

func IsValidAgentCredentialMode(v string) bool {
	switch strings.TrimSpace(v) {
	case AgentCredentialReuseLocal, AgentCredentialIsolated:
		return true
	default:
		return false
	}
}

func ValidateAgentModelID(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	if len(v) > 128 || !utf8.ValidString(v) || strings.IndexFunc(v, unicode.IsControl) >= 0 || strings.HasPrefix(v, "-") {
		return "", apperr.New(apperr.CodeInvalidInput, "智能体模型标识格式无效")
	}
	return v, nil
}

func ValidateAgentSettingsPatch(p AppSettingsPatch) error {
	if p.AgentActiveEngine != nil && !IsValidAgentEngine(*p.AgentActiveEngine) {
		return apperr.New(apperr.CodeInvalidInput, "不支持的智能体引擎类型")
	}
	if p.AgentDefaultCliEngine != nil && !IsValidCliAgentEngine(*p.AgentDefaultCliEngine) {
		return apperr.New(apperr.CodeInvalidInput, "不支持的默认外部智能体引擎")
	}
	if p.AgentCredentialMode != nil && !IsValidAgentCredentialMode(*p.AgentCredentialMode) {
		return apperr.New(apperr.CodeInvalidInput, "不支持的智能体凭据策略")
	}
	if p.AgentKnowledgeDir != nil {
		if _, err := ValidateAgentKnowledgeDir(*p.AgentKnowledgeDir); err != nil {
			return err
		}
	}
	for _, m := range []*string{p.AgentOmniModel, p.AgentCodexModel, p.AgentClaudeModel, p.AgentAgyModel, p.AgentCodebuddyModel} {
		if m != nil {
			if _, err := ValidateAgentModelID(*m); err != nil {
				return err
			}
		}
	}
	if p.AgentCodebuddyAuthMode != nil && !IsValidCodebuddyAuthMode(*p.AgentCodebuddyAuthMode) {
		return apperr.New(apperr.CodeInvalidInput, "不支持的 WorkBuddy 登录环境类型")
	}
	if p.AgentCodebuddyEndpoint != nil {
		if _, err := NormalizeCodebuddyEndpoint(*p.AgentCodebuddyEndpoint); err != nil {
			return err
		}
	}
	return nil
}

func applyAgentModelPatch(dst *string, src *string) {
	if src != nil {
		if m, err := ValidateAgentModelID(*src); err == nil {
			*dst = m
		}
	}
}

func applyAgentSettingsPatch(out *AppSettings, p AppSettingsPatch) {
	if p.AgentDefaultCliEngine != nil && IsValidCliAgentEngine(*p.AgentDefaultCliEngine) {
		out.AgentDefaultCliEngine = strings.TrimSpace(*p.AgentDefaultCliEngine)
	}
	if p.AgentActiveEngine != nil && IsValidAgentEngine(*p.AgentActiveEngine) {
		eng := strings.TrimSpace(*p.AgentActiveEngine)
		out.AgentActiveEngine = eng
		out.AgentEngineChosen = true
		if IsValidCliAgentEngine(eng) && p.AgentDefaultCliEngine == nil {
			out.AgentDefaultCliEngine = eng
		}
	}
	if p.AgentCredentialMode != nil && IsValidAgentCredentialMode(*p.AgentCredentialMode) {
		out.AgentCredentialMode = *p.AgentCredentialMode
	}
	if p.AgentKnowledgeDir != nil {
		if validDir, err := ValidateAgentKnowledgeDir(*p.AgentKnowledgeDir); err == nil {
			out.AgentKnowledgeDir = validDir
		}
	}
	if p.OmniAutoApprove != nil {
		out.OmniAutoApprove = *p.OmniAutoApprove
	}
	applyAgentModelPatch(&out.AgentOmniModel, p.AgentOmniModel)
	applyAgentModelPatch(&out.AgentCodexModel, p.AgentCodexModel)
	applyAgentModelPatch(&out.AgentClaudeModel, p.AgentClaudeModel)
	applyAgentModelPatch(&out.AgentAgyModel, p.AgentAgyModel)
	applyAgentModelPatch(&out.AgentCodebuddyModel, p.AgentCodebuddyModel)
	if p.AgentCodebuddyAuthMode != nil && IsValidCodebuddyAuthMode(*p.AgentCodebuddyAuthMode) {
		out.AgentCodebuddyAuthMode = NormalizeCodebuddyAuthMode(*p.AgentCodebuddyAuthMode)
	}
	if p.AgentCodebuddyEndpoint != nil {
		if ep, err := NormalizeCodebuddyEndpoint(*p.AgentCodebuddyEndpoint); err == nil {
			out.AgentCodebuddyEndpoint = ep
		}
	}
}

func normalizeStoredAgentSettings(s *AppSettings) {
	if IsValidAgentEngine(s.AgentActiveEngine) {
		s.AgentActiveEngine = strings.TrimSpace(s.AgentActiveEngine)
	} else {
		s.AgentActiveEngine = AgentEngineOmni
	}
	if IsValidCliAgentEngine(s.AgentDefaultCliEngine) {
		s.AgentDefaultCliEngine = strings.TrimSpace(s.AgentDefaultCliEngine)
	} else if IsValidCliAgentEngine(s.AgentActiveEngine) {
		s.AgentDefaultCliEngine = s.AgentActiveEngine
	} else {
		s.AgentDefaultCliEngine = AgentEngineCodex
	}
	if IsValidAgentCredentialMode(s.AgentCredentialMode) {
		s.AgentCredentialMode = strings.TrimSpace(s.AgentCredentialMode)
	} else {
		s.AgentCredentialMode = AgentCredentialReuseLocal
	}
	s.AgentKnowledgeDir, _ = ValidateAgentKnowledgeDir(s.AgentKnowledgeDir)
	s.AgentOmniModel, _ = ValidateAgentModelID(s.AgentOmniModel)
	s.AgentCodexModel, _ = ValidateAgentModelID(s.AgentCodexModel)
	s.AgentClaudeModel, _ = ValidateAgentModelID(s.AgentClaudeModel)
	s.AgentAgyModel, _ = ValidateAgentModelID(s.AgentAgyModel)
	s.AgentCodebuddyModel, _ = ValidateAgentModelID(s.AgentCodebuddyModel)
	s.AgentCodebuddyAuthMode = NormalizeCodebuddyAuthMode(s.AgentCodebuddyAuthMode)
	s.AgentCodebuddyEndpoint, _ = NormalizeCodebuddyEndpoint(s.AgentCodebuddyEndpoint)
}
