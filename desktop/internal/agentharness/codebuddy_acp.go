package agentharness

import (
	"context"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

func (d *CodeBuddyDriver) probeACPAuth(ctx context.Context, bin string, env []string, profileDir string) (bool, error) {
	if os.Getenv("CODEBUDDY_API_KEY") != "" || os.Getenv("CODEBUDDY_AUTH_TOKEN") != "" {
		return true, nil
	}
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return false, err
	}
	procCtx, stop := context.WithCancel(ctx)
	defer stop()
	cmd := BuildCommand(procCtx, bin, "--acp", "--strict-mcp-config")
	cmd.Dir, cmd.Env, cmd.Stderr, cmd.WaitDelay = cwd, env, io.Discard, 2*time.Second
	configureChildProcess(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return false, ErrProtocolFailed
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		_ = in.Close()
		return false, ErrProtocolFailed
	}
	if err := cmd.Start(); err != nil {
		return false, ErrProtocolFailed
	}
	guard := bindProcessGuard(cmd)
	defer func() {
		_ = in.Close()
		_ = out.Close()
		stop()
		guard()
		_ = cmd.Wait()
	}()

	rpc := newStdioRPC(in, out)
	var initRes struct {
		Authenticated *bool `json:"authenticated"`
		AuthRequired  bool  `json:"authRequired"`
	}
	if err := rpc.call("initialize", map[string]any{
		"protocolVersion": 1,
		"clientInfo":      map[string]string{"name": "omnimail", "version": "1.0.0"},
		"capabilities":    map[string]any{"fs": map[string]bool{"readTextFile": true, "writeTextFile": false}},
	}, true, &initRes, nil); err != nil {
		return false, err
	}
	if initRes.AuthRequired || (initRes.Authenticated != nil && !*initRes.Authenticated) {
		return false, ErrLoginRequired
	}
	var newRes struct {
		SessionID string `json:"sessionId"`
	}
	err = rpc.call("session/new", map[string]any{
		"cwd":        cwd,
		"mcpServers": []any{},
	}, true, &newRes, nil)
	if err != nil {
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "auth") || strings.Contains(lower, "login") {
			return false, ErrLoginRequired
		}
		return false, err
	}
	return newRes.SessionID != "", nil
}

func runCodeBuddyACPLogin(ctx context.Context, bin, cwd string, env []string, openURL func(string) error) error {
	procCtx, stop := context.WithCancel(ctx)
	defer stop()
	loginEnv := append(append([]string(nil), env...), "BROWSER=echo")
	stderrBuf := &limitedDiagBuf{}
	cmd := BuildCommand(procCtx, bin, "--acp", "--strict-mcp-config")
	cmd.Dir, cmd.Env, cmd.Stderr, cmd.WaitDelay = cwd, loginEnv, stderrBuf, 2*time.Second
	configureChildProcess(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return ErrProtocolFailed
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		_ = in.Close()
		return ErrProtocolFailed
	}
	if err := cmd.Start(); err != nil {
		return ErrProtocolFailed
	}
	guard := bindProcessGuard(cmd)
	var reapOnce sync.Once
	reap := func() {
		reapOnce.Do(func() {
			_ = in.Close()
			_ = out.Close()
			stop()
			guard()
			_ = cmd.Wait()
		})
	}
	defer reap()

	rpc := newStdioRPC(in, out)
	if err := rpc.call("initialize", map[string]any{
		"protocolVersion": 1,
		"clientInfo":      map[string]string{"name": "omnimail", "version": "1.0.0"},
		"capabilities":    map[string]any{"fs": map[string]bool{"readTextFile": true, "writeTextFile": false}},
	}, true, nil, nil); err != nil {
		reap()
		return wrapSubprocessError(err, stderrBuf, "")
	}

	var openedOnce sync.Once
	onEvent := func(msg rpcEnvelope) error {
		if msg.Method == "_codebuddy.ai/authUrl" {
			var p struct {
				AuthURL string `json:"authUrl"`
			}
			if json.Unmarshal(msg.Params, &p) == nil && isTrustedCodeBuddyAuthURL(p.AuthURL) && openURL != nil {
				openedOnce.Do(func() { _ = openURL(strings.TrimSpace(p.AuthURL)) })
			}
		}
		return nil
	}
	if err := rpc.call("authenticate", map[string]string{"methodId": "internal"}, true, nil, onEvent); err != nil {
		reap()
		return wrapSubprocessError(err, stderrBuf, "")
	}
	return nil
}

func isTrustedCodeBuddyAuthURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 0 || len(trimmed) > 8192 {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, allowed := range []string{
		"copilot.tencent.com",
		"www.codebuddy.cn",
		"codebuddy.cn",
		"www.workbuddy.cn",
		"workbuddy.cn",
		"www.codebuddy.ai",
		"codebuddy.ai",
	} {
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return true
		}
	}
	return false
}
