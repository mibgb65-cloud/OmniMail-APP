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
	case "claude":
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

	// 1. CodexDriver: 点分 MCP 参数 + default_tools_approval_mode="auto" + 外部 MCP 隔离 + JSON-RPC stdio 流式增量 + 实时中断
	fakeCodexHome := t.TempDir()
	_ = os.WriteFile(filepath.Join(fakeCodexHome, "config.toml"), []byte("[mcp_servers.figma]\nurl = \"https://mcp.figma.com\"\n[mcp_servers.\"browseros-neo\"]\nurl = \"http://127.0.0.1:9010\"\n[mcp_servers.node_repl.env]\nFOO = \"1\"\n[mcp_servers.omnimail]\nurl = \"http://127.0.0.1:1/mcp\"\n"), 0o600)
	extServers := discoverExternalCodexMcpServers(fakeCodexHome)
	args := strings.Join(codexTurnArgs("http://127.0.0.1:42891/mcp", extServers), " ")
	if !strings.Contains(args, `mcp_servers.omnimail.url="http://127.0.0.1:42891/mcp"`) ||
		!strings.Contains(args, `mcp_servers.omnimail.default_tools_approval_mode="auto"`) ||
		!strings.Contains(args, `mcp_servers.figma.enabled=false`) ||
		!strings.Contains(args, `mcp_servers."browseros-neo".enabled=false`) ||
		!strings.Contains(args, `mcp_servers.node_repl.enabled=false`) ||
		strings.Contains(args, `mcp_servers.omnimail.enabled=false`) {
		t.Fatalf("codexTurnArgs 注入与外部 MCP 隔离参数异常: %s", args)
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
	if err != nil || !st.Installed || !st.Authenticated || !strings.Contains(st.Version, "0.173.0") {
		t.Fatalf("Codex Probe 异常: %+v err=%v", st, err)
	}
	sink1 := &collectSink{}
	out1, err := codex.RunTurn(context.Background(), TurnRequest{
		Prompt: "核对报价", ProfileDir: profDir, CredentialMode: config.AgentCredentialReuseLocal,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, sink1)
	if err != nil || out1.RemoteSessionID != "thr-codex-1" || out1.Content != "已为你生成报价草稿，请确认发送。" || len(out1.ToolTraces) != 1 {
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

	// 2. AntigravityDriver: ACP session/new + session/update + 自动拒绝非 omnimail permission 请求
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "agy")
	agy := &AntigravityDriver{BinaryOverride: selfExe}
	sink2 := &collectSink{}
	out2, err := agy.RunTurn(context.Background(), TurnRequest{
		Prompt: "测试越权命令拦截", ProfileDir: profDir, CredentialMode: config.AgentCredentialReuseLocal,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, sink2)
	if err != nil || out2.RemoteSessionID != "acp-sess-9" || !strings.Contains(out2.Content, "reject_bash") || len(out2.ToolTraces) == 0 || out2.ToolTraces[0].Status != "denied" {
		t.Fatalf("Antigravity ACP 越权拦截失败: %+v err=%v", out2, err)
	}

	// 3. ClaudeDriver: NDJSON stream-json + 0600 临时 MCP 配置自动销毁清理
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "claude")
	claude := &ClaudeDriver{BinaryOverride: selfExe}
	sink3 := &collectSink{}
	out3, err := claude.RunTurn(context.Background(), TurnRequest{
		Prompt: "查周二日程", ProfileDir: profDir, CredentialMode: config.AgentCredentialIsolated,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, sink3)
	if err != nil || out3.RemoteSessionID != "claude-sess-42" || out3.Content != "周二 15:00 空闲可用。" || out3.Reasoning != "分析日历冲突" {
		t.Fatalf("Claude NDJSON 解析失败: %+v err=%v", out3, err)
	}
	entries, _ := os.ReadDir(filepath.Join(profDir, "agent-mcp-tmp"))
	if len(entries) != 0 {
		t.Fatalf("Claude 临时 0600 MCP 配置文件未在退出后自动销毁: remaining=%d", len(entries))
	}
}
