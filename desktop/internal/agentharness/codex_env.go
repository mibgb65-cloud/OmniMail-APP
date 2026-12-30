package agentharness

import (
	"os"
	"strings"

	"omnimail/internal/config"
)

func buildCodexEnv(credentialMode, profileDir string) ([]string, error) {
	env, _, err := buildEngineEnv(credentialMode, profileDir, "codex")
	if err != nil || credentialMode == config.AgentCredentialIsolated {
		return env, err
	}
	if home := strings.TrimSpace(os.Getenv("CODEX_HOME")); home != "" && !hasEnvKey(env, "CODEX_HOME") {
		env = append(env, "CODEX_HOME="+home)
	}
	if key := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); key != "" && !hasEnvKey(env, "OPENAI_API_KEY") {
		env = append(env, "OPENAI_API_KEY="+key)
	}
	return env, nil
}

func hasEnvKey(env []string, key string) bool {
	prefix := key + "="
	for _, value := range env {
		if strings.HasPrefix(value, prefix) {
			return true
		}
	}
	return false
}

func codexOpenAIKey(env []string) string {
	for _, value := range env {
		if strings.HasPrefix(value, "OPENAI_API_KEY=") {
			return strings.TrimPrefix(value, "OPENAI_API_KEY=")
		}
	}
	return ""
}
