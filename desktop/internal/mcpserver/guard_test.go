package mcpserver

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

type testBootstrap struct {
	mu    sync.Mutex
	state profilemgr.BootstrapState
}

func (b *testBootstrap) ReadBootstrapState() profilemgr.BootstrapState {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}

func (b *testBootstrap) WriteBootstrapState(next profilemgr.BootstrapState) error {
	b.mu.Lock()
	b.state = next
	b.mu.Unlock()
	return nil
}

func findFreeLocalPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("分配空闲回环端口失败: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func newTestEnv(t *testing.T) (*profilemgr.Manager, *outbox.Scheduler, *Manager, *events.Bus, int) {
	t.Helper()
	boot := &testBootstrap{
		state: profilemgr.BootstrapState{
			DataDir: t.TempDir(), Initialized: true, ActiveProfileID: "personal", LaunchBehavior: "last-profile",
		},
	}
	bus := events.NewBus()
	prof := profilemgr.NewManager(boot, bus)
	sched := outbox.NewScheduler(oauth.NewTokenManager(), bus)
	sched.SetTransportOverride(func(_ context.Context, _ mailproto.EndpointConfig, _ string, _ []string, _ []byte) error {
		return nil
	})
	mgr := NewManager(prof, sched, bus)
	prof.RegisterHook(sched)
	prof.RegisterHook(mgr)
	if err := prof.InitStartup(); err != nil {
		t.Fatalf("InitStartup 失败: %v", err)
	}
	port := findFreeLocalPort(t)
	enabled := true
	if _, err := prof.UpdateAppSettings(config.AppSettingsPatch{McpEnabled: &enabled, McpPort: &port}); err != nil {
		t.Fatalf("开启 MCP 配置失败: %v", err)
	}
	t.Cleanup(func() {
		mgr.Close()
		prof.Close()
	})
	return prof, sched, mgr, bus, port
}

func TestGuardLoopbackHostOriginTokenLockAndPause(t *testing.T) {
	prof, _, mgr, _, port := newTestEnv(t)

	addr, err := FormatLoopbackListenAddr(port)
	if err != nil || !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatalf("必须强制仅绑定 127.0.0.1，实际=%q err=%v", addr, err)
	}

	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	keyRes, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{
		Name: "Claude Code", Preset: "claude_code", Scopes: []string{ScopeReadMeta}, Transport: TransportMCP, AllAccounts: true,
	}, mgr.EndpointURL(port))
	if err != nil {
		t.Fatalf("CreateClientKey 失败: %v", err)
	}

	handler := mgr.buildHTTPHandler(port)
	pingBody := []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)

	sendReq := func(host, origin, auth string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", bytes.NewReader(pingBody))
		req.Host = host
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		return rr
	}

	// 1. 拒绝非法 Host 与公网 Origin（防 DNS Rebinding）
	if rr := sendReq(fmt.Sprintf("evil.attacker.com:%d", port), "", "Bearer "+keyRes.PlainToken); rr.Code != http.StatusForbidden {
		t.Fatalf("非法 Host 应返回 403，实际=%d", rr.Code)
	}
	if rr := sendReq(fmt.Sprintf("127.0.0.1:%d", port), "https://evil.attacker.com", "Bearer "+keyRes.PlainToken); rr.Code != http.StatusForbidden {
		t.Fatalf("非法 Origin 应返回 403，实际=%d", rr.Code)
	}

	// 2. 合法回环 Host + 空/回环 Origin 放行
	if rr := sendReq(fmt.Sprintf("127.0.0.1:%d", port), fmt.Sprintf("http://localhost:%d", port), "Bearer "+keyRes.PlainToken); rr.Code != http.StatusOK {
		t.Fatalf("合法回环请求应返回 200，实际=%d body=%s", rr.Code, rr.Body.String())
	}

	// 3. 紧急暂停返回 503 + ERR_MCP_PAUSED
	paused := true
	_, _ = prof.UpdateAppSettings(config.AppSettingsPatch{McpPaused: &paused})
	rrPaused := sendReq(fmt.Sprintf("127.0.0.1:%d", port), "", "Bearer "+keyRes.PlainToken)
	if rrPaused.Code != http.StatusServiceUnavailable || !strings.Contains(rrPaused.Body.String(), apperr.CodeMcpPaused) {
		t.Fatalf("紧急暂停应返回 503 + ERR_MCP_PAUSED，实际=%d body=%s", rrPaused.Code, rrPaused.Body.String())
	}
	paused = false
	_, _ = prof.UpdateAppSettings(config.AppSettingsPatch{McpPaused: &paused})

	// 4. 吊销密钥与伪造密钥拒绝
	if rr := sendReq(fmt.Sprintf("127.0.0.1:%d", port), "", "Bearer om_mcp_personal.deadbeefdeadbeefdeadbeef"); rr.Code != http.StatusUnauthorized {
		t.Fatalf("无效 Token 应返回 401，实际=%d", rr.Code)
	}
	secondKey, _ := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{Name: "Temp", Transport: TransportMCP, AllAccounts: true}, mgr.EndpointURL(port))
	_ = RevokeClientKey(sess.DB, secondKey.Client.ID)
	if rr := sendReq(fmt.Sprintf("127.0.0.1:%d", port), "", "Bearer "+secondKey.PlainToken); rr.Code != http.StatusUnauthorized {
		t.Fatalf("已吊销 Token 应返回 401，实际=%d", rr.Code)
	}

	// 5. 跨空间非活跃拒绝 (409 ERR_MCP_PROFILE_INACTIVE) 与 PIN 锁屏熔断 (423 ERR_MCP_PROFILE_LOCKED)
	pinProfile, err := prof.CreateProfile(profilemgr.CreateProfileRequest{Name: "安全空间", PIN: "246810"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = prof.SwitchProfile(pinProfile.ID, "246810")
	rrInactive := sendReq(fmt.Sprintf("127.0.0.1:%d", port), "", "Bearer "+keyRes.PlainToken)
	if rrInactive.Code != http.StatusConflict || !strings.Contains(rrInactive.Body.String(), apperr.CodeMcpProfileInactive) {
		t.Fatalf("非活跃空间 Token 应返回 409 + ERR_MCP_PROFILE_INACTIVE，实际=%d body=%s", rrInactive.Code, rrInactive.Body.String())
	}

	pinSess, _ := prof.ActiveSession()
	pinKey, _ := CreateClientKey(pinSess.DB, pinSess.Meta.ID, CreateClientKeyRequest{Name: "LockedCli", Transport: TransportMCP, AllAccounts: true}, mgr.EndpointURL(port))
	_ = prof.LockProfile(pinProfile.ID)
	rrLocked := sendReq(fmt.Sprintf("127.0.0.1:%d", port), "", "Bearer "+pinKey.PlainToken)
	if rrLocked.Code != http.StatusLocked || !strings.Contains(rrLocked.Body.String(), apperr.CodeMcpProfileLocked) {
		t.Fatalf("PIN 锁屏空间应返回 423 + ERR_MCP_PROFILE_LOCKED，实际=%d body=%s", rrLocked.Code, rrLocked.Body.String())
	}

	// 6. 端口占用冲突返回 ERR_MCP_PORT_IN_USE
	occupy, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupy.Close()
	busyPort := occupy.Addr().(*net.TCPAddr).Port
	_, _ = prof.SwitchProfile("personal", "")
	activeSess, _ := prof.ActiveSession()
	errConflict := mgr.Reconcile(activeSess, config.AppSettings{McpEnabled: true, McpPort: busyPort})
	if apperr.CodeOf(errConflict) != apperr.CodeMcpPortInUse {
		t.Fatalf("期望端口占用返回 ERR_MCP_PORT_IN_USE，实际=%v", errConflict)
	}
}
