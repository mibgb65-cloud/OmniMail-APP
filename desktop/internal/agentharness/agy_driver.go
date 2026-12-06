package agentharness

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"strings"
	"time"
)

type AntigravityDriver struct {
	BinaryOverride string
}

func NewAntigravityDriver() *AntigravityDriver { return &AntigravityDriver{} }

func (d *AntigravityDriver) ID() string { return "agy" }

func (d *AntigravityDriver) Probe(ctx context.Context, credMode string, profileDir string) (EngineStatusDTO, error) {
	st := EngineStatusDTO{
		ID:             "agy",
		Name:           "Antigravity CLI",
		ProtocolLabel:  "agy acp",
		CredentialMode: credMode,
	}
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "agy")
	if err != nil {
		st.StatusSummary = "未检测到 agy 可执行文件"
		return st, nil
	}
	st.Installed = true
	st.ExecutablePath = DisplayBinaryPath(bin)
	env, _, err := buildEngineEnv(credMode, profileDir, "agy")
	if err != nil {
		st.ErrorMessage = err.Error()
		return st, nil
	}
	st.Version = ProbeVersionLine(ctx, bin, env, "--version")

	pCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	authed, pErr := d.probeACP(pCtx, bin, env, profileDir)
	st.Authenticated = authed
	if pErr != nil && !errors.Is(pErr, ErrLoginRequired) {
		st.ErrorMessage = pErr.Error()
	}
	if authed {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 原生 ACP JSON-RPC 2.0 · 凭据已就绪")
	} else {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 待登录授权")
	}
	return st, nil
}

func (d *AntigravityDriver) probeACP(ctx context.Context, bin string, env []string, profileDir string) (bool, error) {
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return false, err
	}
	procCtx, stop := context.WithCancel(ctx)
	defer stop()
	cmd := BuildCommand(procCtx, bin, "acp")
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
	guardCleanup := bindProcessGuard(cmd)
	defer func() {
		_ = in.Close()
		_ = out.Close()
		stop()
		guardCleanup()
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
	return true, nil
}

func (d *AntigravityDriver) StartLogin(ctx context.Context, credMode string, profileDir string, openURL func(string) error) (LoginHandle, error) {
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "agy")
	if err != nil {
		return nil, err
	}
	env, _, err := buildEngineEnv(credMode, profileDir, "agy")
	if err != nil {
		return nil, err
	}
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return nil, err
	}
	return newAsyncLoginHandle(ctx, func(runCtx context.Context) error {
		cmd := BuildCommand(runCtx, bin, "login")
		cmd.Dir, cmd.Env, cmd.WaitDelay = cwd, env, 2*time.Second
		configureChildProcess(cmd)
		out, err := cmd.StdoutPipe()
		if err != nil {
			return ErrProtocolFailed
		}
		cmd.Stderr = io.Discard
		if err := cmd.Start(); err != nil {
			return ErrProtocolFailed
		}
		guardCleanup := bindProcessGuard(cmd)
		defer func() {
			_ = out.Close()
			guardCleanup()
		}()
		raw, _ := io.ReadAll(io.LimitReader(out, 64<<10))
		if openURL != nil {
			if authURL := extractHTTPSURL(string(raw)); authURL != "" {
				_ = openURL(authURL)
			}
		}
		return cmd.Wait()
	}), nil
}

func extractHTTPSURL(text string) string {
	for _, tok := range strings.Fields(text) {
		trimmed := strings.Trim(tok, "()[]<>\"'.,;")
		if strings.HasPrefix(trimmed, "https://") {
			if u, err := url.Parse(trimmed); err == nil && u.Hostname() != "" && u.User == nil {
				return trimmed
			}
		}
	}
	return ""
}

func isAllowedOmnimailPermission(params json.RawMessage) (string, bool) {
	var req struct {
		ToolCall struct {
			Title string `json:"title"`
			Name  string `json:"name"`
			Kind  string `json:"kind"`
		} `json:"toolCall"`
		ToolName string `json:"toolName"`
		Options  []struct {
			OptionID string `json:"optionId"`
			Kind     string `json:"kind"`
		} `json:"options"`
	}
	if json.Unmarshal(params, &req) != nil {
		return "", false
	}
	target := strings.ToLower(strings.TrimSpace(req.ToolName + " " + req.ToolCall.Name + " " + req.ToolCall.Title))
	if !strings.Contains(target, "omnimail") {
		return pickRejectOptionID(req.Options), false
	}
	for _, opt := range req.Options {
		if strings.Contains(strings.ToLower(opt.Kind), "allow") || strings.Contains(strings.ToLower(opt.OptionID), "allow") {
			return opt.OptionID, true
		}
	}
	return "allow", true
}

func pickRejectOptionID(opts []struct {
	OptionID string `json:"optionId"`
	Kind     string `json:"kind"`
}) string {
	for _, opt := range opts {
		if strings.Contains(strings.ToLower(opt.Kind), "reject") || strings.Contains(strings.ToLower(opt.OptionID), "reject") ||
			strings.Contains(strings.ToLower(opt.OptionID), "deny") {
			return opt.OptionID
		}
	}
	return "reject"
}
