package agentharness

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"omnimail/internal/config"
)

type approvalTestSink struct {
	collectSink
	decision PermissionDecision
	prompts  []ToolPermissionRequest
}

func (s *approvalTestSink) RequestToolPermission(_ context.Context, req ToolPermissionRequest) PermissionDecision {
	s.mu.Lock()
	s.prompts = append(s.prompts, req)
	dec := s.decision
	s.mu.Unlock()
	return dec
}

func runMockStreamPermProcess(cfgPath string) {
	if _, err := os.Stat(cfgPath); err != nil {
		os.Exit(2)
	}
	sc := bufio.NewScanner(os.Stdin)
	enc := json.NewEncoder(os.Stdout)
	if !sc.Scan() {
		return
	}
	// 1. 模拟 CodeBuddy 通过 DeferExecuteTool 调用内置 omnimail MCP 工具（应零弹窗静默自动放行）
	_ = enc.Encode(map[string]any{
		"type": "control_request", "request_id": "perm_defer_1",
		"request": map[string]any{
			"subtype":   "can_use_tool",
			"tool_name": "DeferExecuteTool",
			"input":     map[string]any{"toolName": "mcp__omnimail__get_workspace_context", "params": map[string]any{}},
		},
	})
	if !sc.Scan() {
		os.Exit(4)
	}
	var deferResp struct {
		Response struct {
			Response struct {
				Allowed bool `json:"allowed"`
			} `json:"response"`
		} `json:"response"`
	}
	if json.Unmarshal(sc.Bytes(), &deferResp) != nil || !deferResp.Response.Response.Allowed {
		os.Exit(5)
	}

	// 2. 模拟请求非只读工具 Write（应触发 PermissionPrompter 交由用户在 OmniMail 侧栏确认）
	_ = enc.Encode(map[string]any{
		"type": "control_request", "request_id": "perm_write_2",
		"request": map[string]any{
			"subtype":   "can_use_tool",
			"tool_name": "Write",
			"input":     map[string]any{"file_path": "summary.md", "content": "ok"},
		},
	})
	if !sc.Scan() {
		os.Exit(6)
	}
	var writeResp struct {
		Response struct {
			Response struct {
				Allowed bool `json:"allowed"`
			} `json:"response"`
		} `json:"response"`
	}
	_ = json.Unmarshal(sc.Bytes(), &writeResp)
	resultText := "用户已拒绝写入"
	if writeResp.Response.Response.Allowed {
		resultText = "用户已允许写入并完成总结"
	}
	_ = enc.Encode(map[string]any{"type": "result", "session_id": "cbc-perm-sess", "result": resultText})
}

func TestDeferExecuteAutoAllowAndInteractivePermissionBridge(t *testing.T) {
	profDir := t.TempDir()
	workDir := filepath.Join(profDir, "kb")
	_ = os.MkdirAll(workDir, 0o700)

	// 1. DeferExecuteTool 包装 omnimail 工具自动放行
	ev1 := EvaluateToolCallPermission("DeferExecuteTool", json.RawMessage(`{"toolName":"omnimail.get_thread","params":{"id":"m1"}}`), profDir, workDir)
	if ev1.Decision != "auto_allow" || ev1.EffectiveTool != "mcp__omnimail__get_thread" {
		t.Fatalf("DeferExecuteTool omnimail 应自动放行: %+v", ev1)
	}

	// 2. 触碰 secrets.vault 物理硬拦截
	ev2 := EvaluateToolCallPermission("Read", json.RawMessage(`{"file_path":"../secrets.vault"}`), profDir, workDir)
	if ev2.Decision != "hard_deny" {
		t.Fatalf("访问 secrets.vault 必须硬拦截: %+v", ev2)
	}

	// 3. Read 越出工作目录时升级为用户确认
	ev3 := EvaluateToolCallPermission("Read", json.RawMessage(`{"file_path":"../outside.txt"}`), profDir, workDir)
	if ev3.Decision != "ask_user" {
		t.Fatalf("越界 Read 应要求用户确认: %+v", ev3)
	}

	// 4. 子进程双向 stream-json control_request 审批通过与拒绝闭环
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codebuddy")
	t.Setenv("MOCK_STREAM_PERM_REQ", "1")

	drv := &CodeBuddyDriver{BinaryOverride: selfExe}
	allowSink := &approvalTestSink{decision: PermissionAllowOnce}
	outAllow, err := drv.RunTurn(context.Background(), TurnRequest{
		Prompt: "导出摘要", ProfileDir: profDir, CredentialMode: config.AgentCredentialIsolated,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, allowSink)
	if err != nil || outAllow.Content != "用户已允许写入并完成总结" || len(allowSink.prompts) != 1 || allowSink.prompts[0].ToolName != "Write" {
		t.Fatalf("交互式允许闭环异常: out=%+v prompts=%+v err=%v", outAllow, allowSink.prompts, err)
	}

	denySink := &approvalTestSink{decision: PermissionDeny}
	outDeny, err := drv.RunTurn(context.Background(), TurnRequest{
		Prompt: "导出摘要", ProfileDir: profDir, CredentialMode: config.AgentCredentialIsolated,
		McpEndpointURL: "http://127.0.0.1:42891/mcp", McpBearerToken: "tok",
	}, denySink)
	if err != nil || outDeny.Content != "用户已拒绝写入" || len(outDeny.ToolTraces) != 1 || outDeny.ToolTraces[0].Status != "denied" {
		t.Fatalf("交互式拒绝闭环异常: out=%+v err=%v", outDeny, err)
	}
}
