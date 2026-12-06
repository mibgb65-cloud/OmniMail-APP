package agentharness

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"omnimail/internal/config"
)

func TestHelperProcess(t *testing.T) {
	mode := os.Getenv("GO_AGENTHARNESS_MOCK_MODE")
	if mode == "" {
		return
	}
	switch mode {
	case "codex":
		runMockCodexProcess()
	case "agy":
		runMockAgyProcess()
	case "codex_crash":
		_, _ = os.Stderr.WriteString("Error: invalid config token secret-tok\n")
		os.Exit(1)
	case "claude", "codebuddy":
		runMockClaudeProcess()
	}
	os.Exit(0)
}

type collectSink struct {
	mu        sync.Mutex
	text      strings.Builder
	reasoning strings.Builder
	traces    []ToolTraceItem
}

func (s *collectSink) OnReasoningDelta(d string) {
	s.mu.Lock()
	s.reasoning.WriteString(d)
	s.mu.Unlock()
}
func (s *collectSink) OnTextDelta(d string) { s.mu.Lock(); s.text.WriteString(d); s.mu.Unlock() }
func (s *collectSink) OnToolTrace(t ToolTraceItem) {
	s.mu.Lock()
	s.traces = append(s.traces, t)
	s.mu.Unlock()
}

func TestCodexAntigravityAndClaudeDriversWithMockSubprocesses(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	profDir := t.TempDir()
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")

	// 1. CodexDriver: 单条内联 TOML 表原子覆盖 mcp_servers（防止外部 MCP enabled=false 缺失 transport 报错退出）+ stderr 脱敏诊断透传
	args := strings.Join(codexTurnArgs("http://127.0.0.1:42891/mcp"), " ")
	if !strings.Contains(args, `mcp_servers={omnimail={url="http://127.0.0.1:42891/mcp",bearer_token_env_var="OMNIMAIL_EPHEMERAL_MCP_TOKEN",default_tools_approval_mode="auto"}}`) ||
		strings.Contains(args, ".enabled=false") {
		t.Fatalf("codexTurnArgs 内联 TOML 表参数异常: %s", args)
	}
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codex_crash")
	_, crashErr := (&CodexDriver{BinaryOverride: selfExe}).RunTurn(context.Background(), TurnRequest{
		Prompt: "测试崩溃诊断", ProfileDir: profDir, CredentialMode: config.AgentCredentialReuseLocal,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "secret-tok",
	}, &collectSink{})
	if crashErr == nil || crashErr.Error() == "EOF" || !strings.Contains(crashErr.Error(), "[REDACTED]") || strings.Contains(crashErr.Error(), "secret-tok") {
		t.Fatalf("子进程异常退出必须透传脱敏后的 stderr 诊断而非裸露 EOF: %v", crashErr)
	}
	if envJoined := strings.Join(BuildSanitizedEnv(), "\n"); !strings.Contains(envJoined, "NO_PROXY=") || !strings.Contains(envJoined, "127.0.0.1") {
		t.Fatalf("BuildSanitizedEnv 必须确保 127.0.0.1 回环绕过代理: %s", envJoined)
	}
	if !strings.Contains(BuildSystemPrompt("", "", ""), "get_thread") || strings.Contains(BuildSystemPrompt("", "", ""), "get_message") {
		t.Fatal("系统指令必须引用真实存在的 get_thread 工具名称")
	}
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codex")
	codex := &CodexDriver{BinaryOverride: selfExe}
	st, err := codex.Probe(context.Background(), config.AgentCredentialReuseLocal, profDir)
	if err != nil || !st.Installed || !st.Authenticated || !strings.Contains(st.Version, "0.173.0") || st.DefaultModel != "gpt-5.4" || len(st.Models) != 2 {
		t.Fatalf("Codex Probe 异常: %+v err=%v", st, err)
	}
	sink1 := &collectSink{}
	out1, err := codex.RunTurn(context.Background(), TurnRequest{
		Prompt: "核对报价", Model: "o3-pro", ProfileDir: profDir, CredentialMode: config.AgentCredentialReuseLocal,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, sink1)
	if err != nil || out1.RemoteSessionID != "thr-codex-1" || out1.Content != "已为你生成报价草稿，请确认发送。[o3-pro]" || len(out1.ToolTraces) != 1 {
		t.Fatalf("Codex RunTurn 结果不符: %+v err=%v", out1, err)
	}

	t.Setenv("MOCK_CODEX_SLOW", "1")
	intCtx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	outInt, err := codex.RunTurn(intCtx, TurnRequest{
		Prompt: "长任务", ProfileDir: profDir, CredentialMode: config.AgentCredentialReuseLocal,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, &collectSink{})
	if !errors.Is(err, ErrInterrupted) || !outInt.Interrupted {
		t.Fatalf("Codex 实时中断未生效: out=%+v err=%v", outInt, err)
	}
	t.Setenv("MOCK_CODEX_SLOW", "")

	// 2. AntigravityDriver: ACP models 探测 + session/set_model + 自动拒绝非 omnimail permission 请求
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "agy")
	agy := &AntigravityDriver{BinaryOverride: selfExe}
	agySt, err := agy.Probe(context.Background(), config.AgentCredentialReuseLocal, profDir)
	if err != nil || agySt.DefaultModel != "gemini-4-neon-xhigh" || len(agySt.Models) != 2 {
		t.Fatalf("Antigravity Probe 模型探测失败: %+v err=%v", agySt, err)
	}
	sink2 := &collectSink{}
	out2, err := agy.RunTurn(context.Background(), TurnRequest{
		Prompt: "测试越权命令拦截", Model: "claude-opus-4-6-thinking", ProfileDir: profDir, CredentialMode: config.AgentCredentialReuseLocal,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, sink2)
	if err != nil || out2.RemoteSessionID != "acp-sess-9" || !strings.Contains(out2.Content, "reject_bash[claude-opus-4-6-thinking]") || len(out2.ToolTraces) == 0 || out2.ToolTraces[0].Status != "denied" {
		t.Fatalf("Antigravity ACP 越权拦截或模型切换失败: %+v err=%v", out2, err)
	}

	// 3. ClaudeDriver: settings.json 模型探测 + --model 注入 + NDJSON stream-json + 0600 临时 MCP 配置自动销毁
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "claude")
	claudeCfgDir := filepath.Join(profDir, "agent-homes", "claude", ".claude")
	_ = os.MkdirAll(claudeCfgDir, 0o700)
	_ = os.WriteFile(filepath.Join(claudeCfgDir, "settings.json"), []byte(`{"model":"claude-opus-4-6","modelPicker":{"options":[{"label":"DeepSeek V4","model":"deepseek-v4"}]}}`), 0o600)
	claude := &ClaudeDriver{BinaryOverride: selfExe}
	clSt, err := claude.Probe(context.Background(), config.AgentCredentialIsolated, profDir)
	if err != nil || clSt.DefaultModel != "claude-opus-4-6" || len(clSt.Models) < 4 {
		t.Fatalf("Claude Probe 模型探测失败: %+v err=%v", clSt, err)
	}
	sink3 := &collectSink{}
	out3, err := claude.RunTurn(context.Background(), TurnRequest{
		Prompt: "查周二日程", Model: "deepseek-v4", ProfileDir: profDir, CredentialMode: config.AgentCredentialIsolated,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, sink3)
	if err != nil || out3.RemoteSessionID != "claude-sess-42" || out3.Content != "周二 15:00 空闲可用。[deepseek-v4]" || out3.Reasoning != "分析日历冲突" {
		t.Fatalf("Claude NDJSON 解析或模型注入失败: %+v err=%v", out3, err)
	}
	if _, err := config.ValidateAgentModelID("-evil-flag"); err == nil {
		t.Fatal("ValidateAgentModelID 必须拒绝前导连字符命令行注入")
	}
	entries, _ := os.ReadDir(filepath.Join(profDir, "agent-mcp-tmp"))
	if len(entries) != 0 {
		t.Fatalf("Claude 临时 0600 MCP 配置文件未在退出后自动销毁: remaining=%d", len(entries))
	}

	// 4. CodeBuddyDriver: 腾讯 WorkBuddy / CodeBuddy 凭据探测 + 混元/DeepSeek 模型切换 + NDJSON stream-json
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codebuddy")
	t.Setenv("CODEBUDDY_AUTH_TOKEN", "wb-mock-token")
	cbc := &CodeBuddyDriver{BinaryOverride: selfExe}
	cbSt, err := cbc.Probe(context.Background(), config.AgentCredentialIsolated, profDir)
	if err != nil || !cbSt.Installed || !cbSt.Authenticated || cbSt.DefaultModel != "default-model" || len(cbSt.Models) < 6 {
		t.Fatalf("CodeBuddy Probe 失败: %+v err=%v", cbSt, err)
	}
	out4, err := cbc.RunTurn(context.Background(), TurnRequest{
		Prompt: "核对周二日程", Model: "hy4-preview", ProfileDir: profDir, CredentialMode: config.AgentCredentialIsolated,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, &collectSink{})
	if err != nil || out4.RemoteSessionID != "claude-sess-42" || out4.Content != "周二 15:00 空闲可用。[hy4-preview]" {
		t.Fatalf("CodeBuddy RunTurn 失败: %+v err=%v", out4, err)
	}
}
