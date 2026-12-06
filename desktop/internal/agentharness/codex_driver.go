package agentharness

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const bearerEnvVarName = "OMNIMAIL_EPHEMERAL_MCP_TOKEN"

type CodexDriver struct {
	BinaryOverride string
}

func NewCodexDriver() *CodexDriver { return &CodexDriver{} }

func (d *CodexDriver) ID() string { return "codex" }

func (d *CodexDriver) Probe(ctx context.Context, credMode string, profileDir string) (EngineStatusDTO, error) {
	st := EngineStatusDTO{
		ID:             "codex",
		Name:           "OpenAI Codex CLI",
		ProtocolLabel:  "codex app-server",
		CredentialMode: credMode,
	}
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "codex")
	if err != nil {
		st.StatusSummary = "未检测到 codex 可执行文件"
		return st, nil
	}
	st.Installed = true
	st.ExecutablePath = DisplayBinaryPath(bin)
	env, _, err := buildEngineEnv(credMode, profileDir, "codex")
	if err != nil {
		st.ErrorMessage = err.Error()
		return st, nil
	}
	st.Version = ProbeVersionLine(ctx, bin, env, "--version")

	pCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	authed, pErr := d.probeAuth(pCtx, bin, env, profileDir)
	st.Authenticated = authed
	if pErr != nil && !errors.Is(pErr, ErrLoginRequired) {
		st.ErrorMessage = pErr.Error()
	}
	if authed {
		st.StatusSummary = strings.TrimSpace(st.Version + " · JSON-RPC stdio · 已登录")
	} else {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 待登录授权")
	}
	return st, nil
}

func (d *CodexDriver) probeAuth(ctx context.Context, bin string, env []string, profileDir string) (bool, error) {
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return false, err
	}
	err = d.withAppServer(ctx, bin, cwd, env, codexProbeArgs(), func(rpc *stdioRPC) error {
		if err := codexInit(rpc); err != nil {
			return err
		}
		var auth struct {
			Account *struct{ Type string } `json:"account"`
		}
		if err := rpc.call("account/read", map[string]bool{"refreshToken": false}, false, &auth, nil); err != nil {
			return err
		}
		if auth.Account == nil || auth.Account.Type == "" {
			return ErrLoginRequired
		}
		return nil
	})
	if errors.Is(err, ErrLoginRequired) {
		return false, ErrLoginRequired
	}
	return err == nil, err
}

func (d *CodexDriver) StartLogin(ctx context.Context, credMode string, profileDir string, openURL func(string) error) (LoginHandle, error) {
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "codex")
	if err != nil {
		return nil, err
	}
	env, _, err := buildEngineEnv(credMode, profileDir, "codex")
	if err != nil {
		return nil, err
	}
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return nil, err
	}
	return newAsyncLoginHandle(ctx, func(runCtx context.Context) error {
		return d.withAppServer(runCtx, bin, cwd, env, codexProbeArgs(), func(rpc *stdioRPC) error {
			if err := codexInit(rpc); err != nil {
				return err
			}
			var start struct {
				Type, LoginID, AuthURL string
			}
			if err := rpc.call("account/login/start", map[string]any{
				"type": "chatgpt", "useHostedLoginSuccessPage": true,
			}, false, &start, nil); err != nil || start.LoginID == "" || !isValidOpenAILoginURL(start.AuthURL) {
				return ErrProtocolFailed
			}
			if openURL != nil {
				if err := openURL(start.AuthURL); err != nil {
					return err
				}
			}
			for {
				msg, err := rpc.readMessage()
				if err != nil {
					return err
				}
				if msg.Method != "account/login/completed" {
					continue
				}
				var ev struct {
					LoginID string
					Success bool
				}
				if json.Unmarshal(msg.Params, &ev) != nil || ev.LoginID != start.LoginID {
					continue
				}
				if !ev.Success {
					return ErrLoginRequired
				}
				return nil
			}
		})
	}), nil
}

func codexProbeArgs() []string {
	return []string{
		"app-server", "--listen", "stdio://",
		"-c", `web_search="disabled"`,
		"-c", "mcp_servers={}",
		"--disable", "shell_tool", "--disable", "apps", "--disable", "plugins",
		"--disable", "browser_use", "--disable", "computer_use",
	}
}

func codexTurnArgs(endpointURL string) []string {
	return []string{
		"app-server", "--listen", "stdio://",
		"-c", `web_search="disabled"`,
		"-c", fmt.Sprintf("mcp_servers.omnimail.url=%q", endpointURL),
		"-c", fmt.Sprintf("mcp_servers.omnimail.bearer_token_env_var=%q", bearerEnvVarName),
		"--disable", "shell_tool", "--disable", "apps", "--disable", "plugins",
		"--disable", "browser_use", "--disable", "computer_use", "--disable", "hooks",
	}
}

func codexInit(rpc *stdioRPC) error {
	if err := rpc.call("initialize", map[string]any{
		"clientInfo": map[string]any{"name": "omnimail", "title": "OmniMail", "version": "1.0.0"},
	}, false, nil, nil); err != nil {
		return err
	}
	return rpc.notify("initialized", nil, false)
}

func (d *CodexDriver) withAppServer(ctx context.Context, bin, cwd string, env, args []string, fn func(*stdioRPC) error) error {
	procCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := BuildCommand(procCtx, bin, args...)
	cmd.Dir = cwd
	cmd.Env = env
	cmd.Stderr = io.Discard
	cmd.WaitDelay = 2 * time.Second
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
	guardCleanup := bindProcessGuard(cmd)
	defer func() {
		_ = in.Close()
		_ = out.Close()
		cancel()
		guardCleanup()
		_ = cmd.Wait()
	}()
	return fn(newStdioRPC(in, out))
}
