package agentharness

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/config"
)

type ClaudeDriver struct {
	BinaryOverride string
}

func NewClaudeDriver() *ClaudeDriver { return &ClaudeDriver{} }

func (d *ClaudeDriver) ID() string { return "claude" }

func (d *ClaudeDriver) Probe(ctx context.Context, credMode string, profileDir string) (EngineStatusDTO, error) {
	st := EngineStatusDTO{
		ID:             "claude",
		Name:           "Claude Code CLI",
		ProtocolLabel:  "stream-json",
		CredentialMode: credMode,
		Models:         []EngineModelOptionDTO{},
	}
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "claude")
	if err != nil {
		st.StatusSummary = "未检测到 Claude Code CLI"
		return st, nil
	}
	st.Installed = true
	st.ExecutablePath = DisplayBinaryPath(bin)
	env, isoHome, err := buildEngineEnv(credMode, profileDir, "claude")
	if err != nil {
		st.ErrorMessage = err.Error()
		return st, nil
	}
	st.Version = ProbeVersionLine(ctx, bin, env, "--version")
	st.DefaultModel, st.Models = discoverClaudeModels(credMode, isoHome)

	pCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	authed := d.probeAuth(pCtx, bin, env, credMode, isoHome)
	st.Authenticated = authed
	if authed {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 已登录")
	} else {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 待登录授权")
	}
	return st, nil
}

func (d *ClaudeDriver) probeAuth(ctx context.Context, bin string, env []string, credMode, isoHome string) bool {
	cmd := BuildCommand(ctx, bin, "auth", "status", "--json")
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = env
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	configureChildProcess(cmd)
	if err := cmd.Start(); err == nil {
		cleanup := bindProcessGuard(cmd)
		waitErr := cmd.Wait()
		cleanup()
		var res struct {
			LoggedIn *bool `json:"loggedIn"`
		}
		if json.Unmarshal(out.Bytes(), &res) == nil && res.LoggedIn != nil {
			return *res.LoggedIn
		}
		if waitErr == nil && strings.Contains(strings.ToLower(out.String()), "true") {
			return true
		}
	}
	// 兼容旧版 claude CLI 无 auth status 子命令：检查对应 HOME 下是否已有凭据文件
	home := isoHome
	if credMode != config.AgentCredentialIsolated {
		home, _ = os.UserHomeDir()
	}
	if home == "" {
		return false
	}
	for _, rel := range []string{
		filepath.Join(".claude", ".credentials.json"),
		".claude.json",
	} {
		if st, err := os.Stat(filepath.Join(home, rel)); err == nil && st.Size() > 16 {
			return true
		}
	}
	return false
}

func (d *ClaudeDriver) StartLogin(ctx context.Context, credMode string, profileDir string, openURL func(string) error) (LoginHandle, error) {
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "claude")
	if err != nil {
		return nil, err
	}
	env, _, err := buildEngineEnv(credMode, profileDir, "claude")
	if err != nil {
		return nil, err
	}
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return nil, err
	}
	return newAsyncLoginHandle(ctx, func(runCtx context.Context) error {
		cmd := BuildCommand(runCtx, bin, "auth", "login")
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

func writePrivateMcpConfigFile(profileDir, endpointURL, bearerToken string) (string, func(), error) {
	privDir := filepath.Join(profileDir, "agent-mcp-tmp")
	if err := os.MkdirAll(privDir, 0o700); err != nil {
		return "", nil, err
	}
	_ = os.Chmod(privDir, 0o700)
	rnd := make([]byte, 8)
	_, _ = rand.Read(rnd)
	cfgPath := filepath.Join(privDir, "claude-mcp-"+hex.EncodeToString(rnd)+".json")
	cfgData, err := json.Marshal(map[string]any{
		"mcpServers": map[string]any{
			"omnimail": map[string]any{
				"type":    "http",
				"url":     endpointURL,
				"headers": map[string]string{"Authorization": "Bearer " + bearerToken},
			},
		},
	})
	if err != nil {
		return "", nil, err
	}
	if err := os.WriteFile(cfgPath, cfgData, 0o600); err != nil {
		return "", nil, err
	}
	_ = os.Chmod(cfgPath, 0o600)
	cleanup := func() {
		_ = os.Remove(cfgPath)
	}
	return cfgPath, cleanup, nil
}
