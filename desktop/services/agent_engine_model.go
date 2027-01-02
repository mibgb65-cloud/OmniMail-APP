package services

import "omnimail/internal/config"

func resolveEngineModel(eng, explicit string, s config.AppSettings) (string, error) {
	if m, err := config.ValidateAgentModelID(explicit); err != nil || m != "" {
		return m, err
	}
	switch eng {
	case "codex":
		return s.AgentCodexModel, nil
	case "claude":
		return s.AgentClaudeModel, nil
	case "agy":
		return s.AgentAgyModel, nil
	case "codebuddy":
		return s.AgentCodebuddyModel, nil
	default:
		return "", nil
	}
}
