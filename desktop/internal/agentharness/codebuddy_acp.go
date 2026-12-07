package agentharness

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"omnimail/internal/config"
)

var (
	codeBuddyAuthURLTimeout = 12 * time.Second
	errAuthURLTimeout       = errors.New("codebuddy authUrl timeout")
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
	err := attemptCodeBuddyACPLogin(ctx, bin, cwd, env, profileDir, authMode, endpoint, openURL)
	if errors.Is(err, errAuthURLTimeout) && ctx.Err() == nil {
		// 首次拉起若遇到 CLI ProductManager 缓存刷新竞态导致静默未发 authUrl，短暂等待后自动重试一次
		select {
		case <-time.After(300 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
		err = attemptCodeBuddyACPLogin(ctx, bin, cwd, env, profileDir, authMode, endpoint, openURL)
	}
	if errors.Is(err, errAuthURLTimeout) {
		return errors.New("获取 WorkBuddy 登录链接超时，请检查网络连接、系统代理端口是否正常或企业专属域名是否可达")
	}
	return err
}

func attemptCodeBuddyACPLogin(ctx context.Context, bin, cwd string, env []string, profileDir, authMode, endpoint string, openURL func(string) error) error {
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

	procCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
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
	return waitCodeBuddyAuthFlow(procCtx, rpc, methodID, authMode, stderrBuf, reap, openURL)
}
