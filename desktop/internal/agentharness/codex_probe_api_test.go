package agentharness

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"omnimail/internal/config"
)

func TestCodexEnvKeepsAPIAccessInReuseModeOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	t.Setenv("OPENAI_API_KEY", "openai-api-key-fixture")
	reused, err := buildCodexEnv(config.AgentCredentialReuseLocal, t.TempDir())
	if err != nil || !hasEnvKey(reused, "CODEX_HOME") || !hasEnvKey(reused, "OPENAI_API_KEY") {
		t.Fatalf("复用本机配置时应保留 Codex Home 和 API 密钥：env=%v err=%v", envNames(reused), err)
	}
	isolated, err := buildCodexEnv(config.AgentCredentialIsolated, t.TempDir())
	if err != nil || hasEnvKey(isolated, "OPENAI_API_KEY") || !hasEnvKey(isolated, "CODEX_HOME") {
		t.Fatalf("隔离模式不能继承本机 API 密钥：env=%v err=%v", envNames(isolated), err)
	}
}

func envNames(env []string) []string {
	names := make([]string, 0, len(env))
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		names = append(names, name)
	}
	return names
}

func TestCodexAPIKeyIsRedactedFromDiagnostics(t *testing.T) {
	stderr := &limitedDiagBuf{}
	apiKey := "openai-" + "fixture-redaction"
	_, _ = stderr.Write([]byte("request failed for " + apiKey))
	err := wrapSubprocessError(exec.ErrNotFound, stderr, apiKey)
	if err == nil || strings.Contains(err.Error(), apiKey) || !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("Codex API key leaked through subprocess diagnostics: %v", err)
	}
}

func TestCodexProbeAcceptsAccountlessResponsesProvider(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codex_api_only")
	status, err := (&CodexDriver{BinaryOverride: selfExe}).Probe(
		context.Background(), config.AgentCredentialReuseLocal, t.TempDir(),
	)
	if err != nil || !status.Authenticated || status.AuthMode != "api_gateway" || len(status.Models) == 0 {
		t.Fatalf("无账号的 Responses provider 应可用：status=%+v err=%v", status, err)
	}
	if status.StatusSummary != "codex-cli 0.173.0 · API 接口已配置" {
		t.Fatalf("API provider 状态文案错误：%q", status.StatusSummary)
	}
}

func TestCodexProbeUsesOpenAIAPIKeyEnvironment(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codex")
	t.Setenv("OPENAI_API_KEY", "openai-api-key-fixture")
	status, err := (&CodexDriver{BinaryOverride: selfExe}).Probe(
		context.Background(), config.AgentCredentialReuseLocal, t.TempDir(),
	)
	if err != nil || !status.Authenticated || status.AuthMode != "api_key" {
		t.Fatalf("复用模式应向 Codex 提供 API 密钥：status=%+v err=%v", status, err)
	}
}

func TestCodexProbeAcceptsMagpieBearerProviderWithoutAccount(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codex_magpie")
	status, err := (&CodexDriver{BinaryOverride: selfExe}).Probe(
		context.Background(), config.AgentCredentialReuseLocal, t.TempDir(),
	)
	if err != nil || !status.Authenticated || status.AuthMode != "api_gateway" || len(status.Models) == 0 {
		t.Fatalf("Magpie 中转不应要求账号登录：status=%+v err=%v", status, err)
	}
}

func TestCodexProbeStillRequiresLoginWithoutAPIProvider(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codex_signed_out")
	status, err := (&CodexDriver{BinaryOverride: selfExe}).Probe(
		context.Background(), config.AgentCredentialReuseLocal, t.TempDir(),
	)
	if err != nil || status.Authenticated || status.AuthMode != "" || status.StatusSummary != "codex-cli 0.173.0 · 待登录授权" {
		t.Fatalf("没有配置 API provider 时应保留登录提示：status=%+v err=%v", status, err)
	}
}

func TestCodexProbeIgnoresUnselectedMagpieProvider(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codex_unselected_magpie")
	status, err := (&CodexDriver{BinaryOverride: selfExe}).Probe(
		context.Background(), config.AgentCredentialReuseLocal, t.TempDir(),
	)
	if err != nil || status.Authenticated || status.AuthMode != "" {
		t.Fatalf("未选中的 Magpie provider 不能改变当前连接状态：status=%+v err=%v", status, err)
	}
}
