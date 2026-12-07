package agentharness

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"omnimail/internal/config"
)

func (d *CodeBuddyDriver) probeACPAuth(ctx context.Context, bin string, env []string, profileDir, authMode, endpoint string) (bool, error) {
	if os.Getenv("CODEBUDDY_API_KEY") != "" || os.Getenv("CODEBUDDY_AUTH_TOKEN") != "" {
		return true, nil
	}
	if authMode == config.CodebuddyAuthSelfHosted && endpoint == "" {
		return false, ErrLoginRequired
	}
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return false, err
	}
	settingsPath, removeSettings, err := writeCodeBuddySettingsOverlay(profileDir, authMode, endpoint)
	if err != nil {
		return false, err
	}
	defer removeSettings()

	envName, _ := codeBuddyEnvAndMethod(authMode)
	acpEnv := append(append([]string(nil), env...), "CODEBUDDY_INTERNET_ENVIRONMENT="+envName)
	args := []string{"--acp", "--strict-mcp-config"}
	if settingsPath != "" {
		args = append(args, "--settings", settingsPath)
	}

	procCtx, stop := context.WithCancel(ctx)
	defer stop()
	cmd := BuildCommand(procCtx, bin, args...)
	cmd.Dir, cmd.Env, cmd.Stderr, cmd.WaitDelay = cwd, acpEnv, io.Discard, 2*time.Second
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
	err = rpc.call("session/new", map[string]any{"cwd": cwd, "mcpServers": []any{}}, true, &newRes, nil)
	if err != nil {
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "auth") || strings.Contains(lower, "login") {
			return false, ErrLoginRequired
		}
		return false, err
	}
	return newRes.SessionID != "", nil
}

func runCodeBuddyACPLogin(ctx context.Context, bin, cwd string, env []string, profileDir, authMode, endpoint string, openURL func(string) error) error {
	if authMode == config.CodebuddyAuthSelfHosted && endpoint == "" {
		return errors.New("请先填写企业专属域名（例如 https://corp.sso.copilot.tencent.com）后再点击登录授权")
	}
	settingsPath, removeSettings, err := writeCodeBuddySettingsOverlay(profileDir, authMode, endpoint)
	if err != nil {
		return err
	}
	defer removeSettings()

	envName, methodID := codeBuddyEnvAndMethod(authMode)
	loginEnv := append(append([]string(nil), env...), "BROWSER=echo", "CODEBUDDY_INTERNET_ENVIRONMENT="+envName)
	args := []string{"--acp", "--strict-mcp-config"}
	if settingsPath != "" {
		args = append(args, "--settings", settingsPath)
	}

	procCtx, stop := context.WithCancel(ctx)
	defer stop()
	stderrBuf := &limitedDiagBuf{}
	cmd := BuildCommand(procCtx, bin, args...)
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
			if json.Unmarshal(msg.Params, &p) == nil && isTrustedCodeBuddyAuthURL(p.AuthURL, authMode) && openURL != nil {
				openedOnce.Do(func() { _ = openURL(strings.TrimSpace(p.AuthURL)) })
			}
		}
		return nil
	}
	if err := rpc.call("authenticate", map[string]string{"methodId": methodID}, true, nil, onEvent); err != nil {
		reap()
		return wrapSubprocessError(err, stderrBuf, "")
	}
	return nil
}
