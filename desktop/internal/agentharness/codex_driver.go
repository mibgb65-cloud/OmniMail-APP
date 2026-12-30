package agentharness

import (
	"context"
	"encoding/json"
	"io"
	"time"
)

const bearerEnvVarName = "OMNIMAIL_EPHEMERAL_MCP_TOKEN"

type CodexDriver struct {
	BinaryOverride string
}

func NewCodexDriver() *CodexDriver { return &CodexDriver{} }

func (d *CodexDriver) ID() string { return "codex" }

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
