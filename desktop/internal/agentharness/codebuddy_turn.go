package agentharness

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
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
		"--permission-mode", "dontAsk",
		"--strict-mcp-config",
		"--mcp-config", mcpConfigPath,
		"--allowedTools", "mcp__omnimail__*,Read,Glob,Grep",
		"--disallowedTools", "Bash,Write,Edit,MultiEdit,NotebookEdit,WebFetch",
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

	sysPrompt := BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt)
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

	userMsg := map[string]any{
		"type": "user",
		"message": map[string]any{
			"role":    "user",
			"content": []map[string]string{{"type": "text", "text": req.Prompt}},
		},
	}
	if err := json.NewEncoder(in).Encode(userMsg); err != nil {
		return TurnOutcome{}, ErrProtocolFailed
	}
	_ = in.Close()

	outcome := TurnOutcome{RemoteSessionID: strings.TrimSpace(req.RemoteSessionID), ToolTraces: []ToolTraceItem{}}
	var contentBuf, reasonBuf strings.Builder
	streamedText, isErrResult := false, false
	filterSink := &codeBuddyAuthFilterSink{inner: sink}
	scanner := bufio.NewScanner(io.LimitReader(out, 32<<20))
	scanner.Buffer(make([]byte, 8192), 2<<20)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var resCheck struct {
			Type    string `json:"type"`
			IsError bool   `json:"is_error"`
		}
		if json.Unmarshal(line, &resCheck) == nil && resCheck.Type == "result" && resCheck.IsError {
			isErrResult = true
		}
		parseClaudeStreamLine(line, &contentBuf, &reasonBuf, &streamedText, &outcome, filterSink)
	}
	waitErr := cmd.Wait()
	outcome.Content = strings.TrimSpace(contentBuf.String())
	outcome.Reasoning = strings.TrimSpace(reasonBuf.String())
	if ctx.Err() != nil {
		outcome.Interrupted = true
		return outcome, ErrInterrupted
	}
	if isCodeBuddyAuthRequiredText(outcome.Content) || isCodeBuddyAuthRequiredText(string(stderrBuf.buf)) {
		outcome.Content = ""
		return outcome, errors.New("WorkBuddy / CodeBuddy 尚未登录或登录态已过期，请点击登录授权后重试")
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
