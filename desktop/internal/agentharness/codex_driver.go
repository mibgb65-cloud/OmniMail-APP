package agentharness

import (
	"context"
	"encoding/json"
	"errors"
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
		Models:         []EngineModelOptionDTO{},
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

	pCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	authed, defModel, models, pErr := d.probeAuthAndModels(pCtx, bin, env, profileDir)
	st.Authenticated = authed
	st.DefaultModel = defModel
	if len(models) > 0 {
		st.Models = models
	}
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

func (d *CodexDriver) probeAuthAndModels(ctx context.Context, bin string, env []string, profileDir string) (bool, string, []EngineModelOptionDTO, error) {
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return false, "", nil, err
	}
	var defModel string
	var models []EngineModelOptionDTO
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
		defModel, models = codexReadModels(rpc)
		return nil
	})
	if errors.Is(err, ErrLoginRequired) {
		return false, "", nil, ErrLoginRequired
	}
	return err == nil, defModel, models, err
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

func codexInit(rpc *stdioRPC) error {
	if err := rpc.call("initialize", map[string]any{
		"capabilities": map[string]bool{"experimentalApi": true},
		"clientInfo":   map[string]any{"name": "omnimail", "title": "OmniMail", "version": "1.0.0"},
	}, false, nil, nil); err != nil {
		return err
	}
	return rpc.notify("initialized", nil, false)
}

func (d *CodexDriver) withAppServer(ctx context.Context, bin, cwd string, env, args []string, fn func(*stdioRPC) error) (runErr error) {
	// 子进程在等待中被取消时保留原因，避免将超时显示为 EOF 或协议错误。
	defer func() {
		if ctx.Err() != nil {
			runErr = ctx.Err()
		}
	}()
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
