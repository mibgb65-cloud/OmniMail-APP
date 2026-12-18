package services

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"omnimail/internal/agentharness"
	"omnimail/internal/profilemgr"
	"os"
	"testing"
	"time"
)

func TestMcpCatalogServiceHelper(t *testing.T) {
	if os.Getenv("GO_AGENTHARNESS_MOCK_MODE") != "catalog-delayed" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	for scanner.Scan() {
		var req struct {
			ID     json.RawMessage
			Method string
		}
		if json.Unmarshal(scanner.Bytes(), &req) != nil || len(req.ID) == 0 {
			continue
		}
		result := map[string]any{}
		if req.Method == "mcpServerStatus/list" {
			time.Sleep(9 * time.Second)
			result["data"] = []any{map[string]any{"name": "fixture", "runtimeStatus": nil, "toolsError": nil, "tools": map[string]any{"lookup": map[string]string{"name": "lookup", "title": "Lookup"}}}}
		}
		_ = encoder.Encode(map[string]any{"id": req.ID, "result": result})
	}
	os.Exit(0)
}

func catalogTestService(t *testing.T) *AgentService {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "catalog-delayed")
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=^TestMcpCatalogServiceHelper$")
	boot := &aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}
	mgr := profilemgr.NewManager(boot, nil)
	t.Cleanup(mgr.Close)
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	svc := NewAgentService(mgr, nil, nil)
	svc.drivers["codex"] = &agentharness.CodexDriver{BinaryOverride: bin}
	return svc
}

func TestCodexMcpCatalogAllowsSlowDiscovery(t *testing.T) {
	svc := catalogTestService(t)
	servers, err := svc.ListCodexMcpServers(t.Context(), "")
	if err != nil || len(servers) != 1 || len(servers[0].Tools) != 1 {
		t.Fatalf("有效目录应能完成读取，服务数=%d err=%v", len(servers), err)
	}
}

func TestCodexMcpCatalogCancellationRetainsCause(t *testing.T) {
	svc := catalogTestService(t)
	ctx, cancel := context.WithTimeout(t.Context(), 120*time.Millisecond)
	defer cancel()
	_, err := svc.ListCodexMcpServers(ctx, "")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("目录等待取消应保留超时原因，收到 %v", err)
	}
}
