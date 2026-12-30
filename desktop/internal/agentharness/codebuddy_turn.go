package agentharness

import (
	"context"
	"errors"
	"strings"
	"time"

	"omnimail/internal/config"
)

func buildCodeBuddyTurnArgs(mcpConfigPath, settingsPath, sysPrompt, resumeSessionID, model string) []string {
	args := []string{
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--include-partial-messages",
		"--verbose",
		"--permission-mode", "default",
		"--strict-mcp-config",
		"--mcp-config", mcpConfigPath,
		"--allowedTools", "mcp__omnimail__*,ToolSearch,Read,Glob,Grep",
		"--append-system-prompt", sysPrompt,
	}
	if strings.TrimSpace(settingsPath) != "" {
		args = append(args, "--settings", settingsPath)
	}
	m := strings.TrimSpace(model)
	if m != "" && m != "default-model" && m != "auto" {
		args = append(args, "--model", m)
	}
	if sid := strings.TrimSpace(resumeSessionID); sid != "" {
		args = append(args, "--resume", sid)
	}
	return args
}

func (d *CodeBuddyDriver) RunTurn(ctx context.Context, req TurnRequest, sink EventSink) (TurnOutcome, error) {
	authMode, endpoint := resolveCodeBuddyAuthConfig(req.ProfileDir)
	if authMode == config.CodebuddyAuthSelfHosted && endpoint == "" {
		return TurnOutcome{}, errors.New("请先填写企业专属域名（例如 https://corp.sso.copilot.tencent.com）后再发起对话")
	}
	bin, err := d.resolveBinary()
	if err != nil {
		return TurnOutcome{}, err
	}
	env, _, err := buildEngineEnv(req.CredentialMode, req.ProfileDir, "codebuddy")
	if err != nil {
		return TurnOutcome{}, err
	}
	envName, _ := codeBuddyEnvAndMethod(authMode)
	env = append(env, "CODEBUDDY_INTERNET_ENVIRONMENT="+envName)
	cwd, err := ResolveWorkingDir(req.ProfileDir, req.KnowledgeDir)
	if err != nil {
		return TurnOutcome{}, err
	}

	mcpCfgPath, removeCfg, err := writePrivateMcpConfigFile(req.ProfileDir, req.McpEndpointURL, req.McpBearerToken)
	if err != nil {
		return TurnOutcome{}, err
	}
	defer removeCfg()
	settingsPath, removeSettings, err := writeCodeBuddySettingsOverlay(req.ProfileDir, authMode, endpoint)
	if err != nil {
		return TurnOutcome{}, err
	}
	defer removeSettings()

	sysPrompt := BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt, req.AdvancedPermissions)
	args := buildCodeBuddyTurnArgs(mcpCfgPath, settingsPath, sysPrompt, req.RemoteSessionID, req.Model)

	procCtx, stopProc := context.WithCancel(ctx)
	defer stopProc()
	stderrBuf := &limitedDiagBuf{}
	cmd := BuildCommand(procCtx, bin, args...)
	cmd.Dir, cmd.Env, cmd.Stderr, cmd.WaitDelay = cwd, env, stderrBuf, 2*time.Second
	configureChildProcess(cmd)

	in, err := cmd.StdinPipe()
	if err != nil {
		return TurnOutcome{}, ErrProtocolFailed
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		_ = in.Close()
		return TurnOutcome{}, ErrProtocolFailed
	}
	if err := cmd.Start(); err != nil {
		return TurnOutcome{}, ErrProtocolFailed
	}
	guardCleanup := bindProcessGuard(cmd)
	defer func() {
		_ = in.Close()
		_ = out.Close()
		stopProc()
		guardCleanup()
		_ = cmd.Wait()
	}()

	outcome := TurnOutcome{RemoteSessionID: strings.TrimSpace(req.RemoteSessionID), ToolTraces: []ToolTraceItem{}}
	filterSink := &codeBuddyAuthFilterSink{inner: sink}
	content, reasoning, isErrResult, sendErr := consumeStreamJsonTurn(
		ctx, in, out, req.Prompt, req.Images, req.ProfileDir, cwd, req.AdvancedPermissions, &outcome, filterSink,
	)
	if sendErr != nil {
		return TurnOutcome{}, sendErr
	}
	waitErr := cmd.Wait()
	outcome.Content = content
	outcome.Reasoning = reasoning
	if ctx.Err() != nil {
		outcome.Interrupted = true
		return outcome, ErrInterrupted
	}
	if isCodeBuddyAuthRequiredText(outcome.Content) || isCodeBuddyAuthRequiredText(string(stderrBuf.buf)) {
		outcome.Content = ""
		return outcome, errors.New("WorkBuddy / CodeBuddy 尚未登录或登录已过期，请重新登录授权")
	}
	if (waitErr != nil || isErrResult) && outcome.Content == "" {
		return outcome, wrapSubprocessError(ErrProtocolFailed, stderrBuf, req.McpBearerToken)
	}
	return outcome, nil
}

func isCodeBuddyAuthRequiredText(s string) bool {
	return strings.Contains(s, "Authentication required") || strings.Contains(s, "Please use /login")
}

type codeBuddyAuthFilterSink struct {
	inner EventSink
}

func (f *codeBuddyAuthFilterSink) OnReasoningDelta(d string) {
	if f.inner != nil {
		f.inner.OnReasoningDelta(d)
	}
}

func (f *codeBuddyAuthFilterSink) OnTextDelta(d string) {
	if f.inner != nil && !isCodeBuddyAuthRequiredText(d) {
		f.inner.OnTextDelta(d)
	}
}

func (f *codeBuddyAuthFilterSink) OnToolTrace(t ToolTraceItem) {
	if f.inner != nil {
		f.inner.OnToolTrace(t)
	}
}

func (f *codeBuddyAuthFilterSink) RequestToolPermission(ctx context.Context, req ToolPermissionRequest) PermissionDecision {
	if prompter, ok := f.inner.(PermissionPrompter); ok && prompter != nil {
		return prompter.RequestToolPermission(ctx, req)
	}
	return PermissionDeny
}
