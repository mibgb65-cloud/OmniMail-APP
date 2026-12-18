package agentharness

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/config"
)

func TestCodexIsolatedLocalProvider(t *testing.T) {
	if os.Getenv("OMNIMAIL_TEST_CODEX_RPC") != "1" {
		t.Skip("需要本机 Codex app-server")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Second)
	defer cancel()
	profile := t.TempDir()
	var calls atomic.Int32
	catalogDone := make(chan bool, 1)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/responses") || r.Method != "POST" {
			http.NotFound(w, r)
			return
		}
		var input struct {
			Input     json.RawMessage
			Model     string
			Reasoning struct{ Effort string }
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
			return
		}
		if input.Reasoning.Effort != "high" {
			t.Errorf("未应用指定推理强度: %q", input.Reasoning.Effort)
		}
		num := calls.Add(1)
		if num == 1 && !strings.Contains(string(input.Input), "Return the fixture result.") {
			t.Error("未收到测试技能正文")
		}
		select {
		case ok := <-catalogDone:
			if !ok {
				t.Error("本轮目录缺少测试工具")
			}
		case <-time.After(6 * time.Second):
			t.Error("未收到运行中的工具目录")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, event := range []string{
			`{"type":"response.created","response":{"id":"resp_fixture","status":"in_progress","output":[]}}`,
			`{"type":"response.output_item.added","output_index":0,"item":{"id":"msg_a","type":"message","role":"assistant","content":[]}}`,
			`{"type":"response.output_text.delta","item_id":"msg_a","output_index":0,"content_index":0,"delta":"已完成"}`,
			`{"type":"response.output_item.done","output_index":0,"item":{"id":"msg_a","type":"message","role":"assistant","content":[{"type":"output_text","text":"已完成"}]}}`,
			`{"type":"response.completed","response":{"id":"resp_fixture","status":"completed","output":[],"usage":{"input_tokens":41,"output_tokens":5,"total_tokens":46}}}`,
		} {
			fmt.Fprintf(w, "data: %s\n\n", event)
		}
		t.Logf("local response #%d", num)
	}))
	defer provider.Close()
	home, err := resolveIsolatedHomeDir(profile, "codex")
	if err != nil {
		t.Fatal(err)
	}
	skillDir := filepath.Join(home, "skills", "omni-fixture")
	if err = os.MkdirAll(skillDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: omni-fixture\ndescription: local test skill\n---\nReturn the fixture result.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := fmt.Sprintf(`model = "gpt-5.4"
model_provider = "fixture"
[model_providers.fixture]
name = "Test"
base_url = "%s/v1"
wire_api = "responses"
requires_openai_auth = false
`, provider.URL)
	mcp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var msg struct {
			ID     any
			Method string
		}
		_ = json.NewDecoder(r.Body).Decode(&msg)
		if msg.ID == nil {
			w.WriteHeader(202)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		response := map[string]any{"jsonrpc": "2.0", "id": msg.ID}
		switch msg.Method {
		case "initialize":
			response["result"] = map[string]any{"protocolVersion": "2025-03-26", "serverInfo": map[string]string{"name": "fixture", "version": "1"}, "capabilities": map[string]any{"tools": map[string]any{}}}
		case "tools/list":
			response["result"] = json.RawMessage(`{"tools":[{"name":"lookup_fixture","title":"Lookup","inputSchema":{"type":"object"}}]}`)
		default:
			response["error"] = map[string]any{"code": -32601, "message": "unsupported"}
		}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer mcp.Close()
	cfg += fmt.Sprintf("\n[mcp_servers.reference]\nurl = %q\n", mcp.URL+"/notes")
	if err = os.WriteFile(filepath.Join(home, "config.toml"), []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	drv := NewCodexDriver()
	req := TurnRequest{ProfileDir: profile, CredentialMode: config.AgentCredentialIsolated, Prompt: "请确认测试", Model: "gpt-5.4", Effort: "high", McpEndpointURL: mcp.URL + "/mcp", McpBearerToken: "isolated-fixture"}
	req.SkillID = "codex:omni-fixture"
	idle, err := drv.ListMcpServers(ctx, req.CredentialMode, profile, "")
	if !hasFixtureTool(idle, "reference") || err != nil {
		t.Errorf("空闲目录未返回测试服务: %v, %v", idle, err)
	}
	req.OnCatalogReady = func(list func(context.Context) ([]McpServerInfo, error)) {
		go func() {
			servers, err := list(ctx)
			if err != nil || !hasFixtureTool(servers, "omnimail") || !hasFixtureTool(servers, "reference") {
				t.Errorf("本轮目录异常: %v, %v", servers, err)
			}
			catalogDone <- err == nil
		}()
	}
	var last CodexProgress
	req.OnProgress = func(p CodexProgress) { last = p }
	for i := 0; i < 2; i++ {
		result, err := drv.RunTurn(ctx, req, &collectSink{})
		if err != nil {
			t.Fatalf("第 %d 轮失败: %v", i+1, err)
		}
		if result.Content != "已完成" || result.RemoteSessionID == "" || i > 0 && req.RemoteSessionID != result.RemoteSessionID {
			t.Fatalf("轮次 %d 结果错误，输出长度 %d", i+1, len(result.Content))
		}
		req.RemoteSessionID = result.RemoteSessionID
		if last.Usage == nil || last.McpStatus != "ready" {
			t.Fatalf("用量或连接状态异常: usage=%v mcp=%s", last.Usage != nil, last.McpStatus)
		}
		t.Logf("turn %d completed, usage and MCP ready", i+1)
	}
	if calls.Load() != 2 {
		t.Fatalf("模型请求数 %d", calls.Load())
	}
	history, err := drv.History(ctx, req, "")
	if err != nil || len(history.Entries) != 4 || history.Entries[0].Role != "user" || history.Entries[3].Text != "已完成" {
		t.Fatalf("读取原生会话失败 len=%d err=%v", len(history.Entries), err)
	}
	t.Log("native history matched both turns")
	list, err := drv.ListSkills(ctx, config.AgentCredentialIsolated, profile, "")
	if err != nil || len(list) == 0 {
		t.Fatalf("技能未加载 %v", err)
	}
	for _, enabled := range []bool{false, true} {
		if err := drv.SetSkillEnabled(ctx, req.CredentialMode, profile, "", req.SkillID, enabled); err != nil {
			t.Fatalf("切换技能失败 %v", err)
		}
		current, err := drv.ListSkills(ctx, req.CredentialMode, profile, "")
		found := false
		for _, sk := range current {
			if sk.ID == req.SkillID && sk.Disabled != enabled {
				found = true
			}
		}
		if err != nil || !found {
			t.Fatalf("技能设置未生效 enabled=%v err=%v", enabled, err)
		}
	}
	t.Log("skill settings persisted")
	fork, err := drv.MaintainThread(ctx, req, "fork")
	if err != nil || fork == req.RemoteSessionID {
		t.Fatalf("创建分支失败: %v", err)
	}
	t.Log("native skill and fork passed")
	req.RemoteSessionID = fork
	for _, op := range []string{"archive", "restore"} {
		if _, err = drv.MaintainThread(ctx, req, op); err != nil {
			t.Fatalf("%s failed: %v", op, err)
		}
	}
	t.Log("archive and restore passed")
}
