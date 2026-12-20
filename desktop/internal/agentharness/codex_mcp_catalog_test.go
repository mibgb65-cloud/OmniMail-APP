package agentharness

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"omnimail/internal/config"
	"os"
	"testing"
	"time"
)

func TestCodexMcpCatalogScopedAndFiltered(t *testing.T) {
	input, output := io.Pipe()
	defer input.Close()
	defer output.Close()
	c := codexControl{rpc: newStdioRPC(output, bytes.NewReader(nil)), threadID: "current"}
	ctx, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	defer c.finish()
	type outcome struct {
		info []McpServerInfo
		err  error
	}
	done := make(chan outcome, 1)
	go func() { info, err := c.listMcpServers(ctx); done <- outcome{info, err} }()
	decoder := json.NewDecoder(input)
	for i := 0; i < 2; i++ {
		var request rpcEnvelope
		if err := decoder.Decode(&request); err != nil {
			t.Fatal(err)
		}
		var params struct{ ThreadID, Cursor string }
		if json.Unmarshal(request.Params, &params) != nil || params.ThreadID != "current" || request.Method != "mcpServerStatus/list" || (i == 1 && params.Cursor != "next") {
			t.Fatal("目录请求线程或游标有误")
		}
		data := `{"data":[{"name":"notes","httpUrl":"omitted","runtimeStatus":"connected","tools":{"a":{"name":"find_notes","title":"Find notes","inputSchema":{"test":"omitted"}},"invalid":{"name":"bad\nname"}}}],"nextCursor":"next"}`
		if i == 1 {
			data = `{"data":[{"name":"unavailable","toolsError":"omitted"}]}`
		}
		c.resolve(rpcEnvelope{ID: request.ID, Result: json.RawMessage(data)})
	}
	res := <-done
	if res.err != nil || len(res.info) != 2 || len(res.info[0].Tools) != 1 || res.info[0].Tools[0].Name != "find_notes" || res.info[1].Status != "failed" {
		t.Fatalf("目录结果错误 %v", res.err)
	}
	payload, _ := json.Marshal(res.info)
	if bytes.Contains(payload, []byte("omitted")) {
		t.Fatal("目录包含内部配置数据")
	}
}

func hasFixtureTool(servers []McpServerInfo, name string) bool {
	for _, server := range servers {
		if server.Name == name && len(server.Tools) == 1 && server.Tools[0].Name == "lookup_fixture" {
			return true
		}
	}
	return false
}

func TestCancelledCodexStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	result, err := NewCodexDriver().RunTurn(ctx, TurnRequest{ProfileDir: t.TempDir()}, &collectSink{})
	if !result.Interrupted || err != ErrInterrupted {
		t.Fatal("启动期未显示中断")
	}
}

func TestCodexConfiguredMcpCatalog(t *testing.T) {
	if os.Getenv("OMNIMAIL_TEST_CODEX_CATALOG") != "1" {
		t.Skip("只读验证本机 Codex 配置的工具目录")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	drv := NewCodexDriver()
	drv.BinaryOverride = os.Getenv("OMNIMAIL_TEST_CODEX_BINARY")
	start := time.Now()
	servers, err := drv.ListMcpServers(ctx, config.AgentCredentialReuseLocal, t.TempDir(), "")
	if err != nil {
		t.Fatalf("本机目录查询失败，错误类型 %T", err)
	}
	tools := 0
	failed := 0
	for _, server := range servers {
		tools += len(server.Tools)
		if server.Status == "failed" {
			failed++
		}
	}
	t.Logf("目录已读取，服务 %d，工具 %d，不可用服务 %d，耗时 %s", len(servers), tools, failed, time.Since(start).Round(time.Millisecond))
}
