package agentharness

import (
	"context"
	"io"
	"strings"
	"time"
)

type CodeBuddyDriver struct {
	BinaryOverride string
}

func NewCodeBuddyDriver() *CodeBuddyDriver { return &CodeBuddyDriver{} }

func (d *CodeBuddyDriver) ID() string { return "codebuddy" }

func (d *CodeBuddyDriver) Probe(ctx context.Context, credMode string, profileDir string) (EngineStatusDTO, error) {
	st := EngineStatusDTO{
		ID:             "codebuddy",
		Name:           "WorkBuddy / CodeBuddy",
		ProtocolLabel:  "stream-json · MCP",
		CredentialMode: credMode,
		Models:         []EngineModelOptionDTO{},
	}
	bin, liteWb, err := d.resolveBinary()
	if err != nil {
		st.StatusSummary = "未检测到 codebuddy / WorkBuddy CLI"
		return st, nil
	}
	st.Installed = true
	st.ExecutablePath = DisplayBinaryPath(bin)
	env, isoHome, err := buildEngineEnv(credMode, profileDir, "codebuddy")
	if err != nil {
		st.ErrorMessage = err.Error()
		return st, nil
	}
	if liteWb {
		env = append(env, "CODEBUDDY_FORCE_LITE_WB_BUNDLE=1")
	}
	st.Version = ProbeVersionLine(ctx, bin, env, "--version")
	st.DefaultModel, st.Models = discoverCodeBuddyModels(credMode, isoHome)
	st.Authenticated = hasCodeBuddyCredentials(credMode, isoHome)
	if st.Authenticated {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 腾讯混元/DeepSeek · 凭据已就绪")
	} else {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 待登录授权")
	}
	return st, nil
}

func (d *CodeBuddyDriver) StartLogin(ctx context.Context, credMode string, profileDir string, openURL func(string) error) (LoginHandle, error) {
	bin, liteWb, err := d.resolveBinary()
	if err != nil {
		return nil, err
	}
	env, _, err := buildEngineEnv(credMode, profileDir, "codebuddy")
	if err != nil {
		return nil, err
	}
	if liteWb {
		env = append(env, "CODEBUDDY_FORCE_LITE_WB_BUNDLE=1")
	}
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return nil, err
	}
	return newAsyncLoginHandle(ctx, func(runCtx context.Context) error {
		procCtx, stop := context.WithCancel(runCtx)
		defer stop()
		cmd := BuildCommand(procCtx, bin, "--acp", "--strict-mcp-config")
		cmd.Dir, cmd.Env, cmd.Stderr, cmd.WaitDelay = cwd, env, io.Discard, 2*time.Second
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
		defer func() {
			_ = in.Close()
			_ = out.Close()
			stop()
			guard()
			_ = cmd.Wait()
		}()
		rpc := newStdioRPC(in, out)
		if err := rpc.call("initialize", map[string]any{
			"protocolVersion": 1,
			"clientInfo":      map[string]string{"name": "omnimail", "version": "1.0.0"},
			"capabilities":    map[string]any{"fs": map[string]bool{"readTextFile": true, "writeTextFile": false}},
		}, true, nil, nil); err != nil {
			return err
		}
		_ = openURL
		return rpc.call("authenticate", map[string]string{"methodId": "internal"}, true, nil, nil)
	}), nil
}

func (d *CodeBuddyDriver) resolveBinary() (string, bool, error) {
	if strings.TrimSpace(d.BinaryOverride) != "" {
		b, err := ResolveTrustedBinary(d.BinaryOverride, "codebuddy")
		return b, false, err
	}
	for _, name := range []string{"codebuddy", "cbc", "codebuddy-code"} {
		if b, err := ResolveTrustedBinary("", name); err == nil {
			return b, false, nil
		}
	}
	if b, ok := discoverBundledWorkBuddyCLI(); ok {
		return b, true, nil
	}
	return "", false, ErrMissingExecutable
}
