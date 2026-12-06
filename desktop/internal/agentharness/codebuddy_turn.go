package agentharness

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
)

func buildCodeBuddyTurnArgs(mcpConfigPath, sysPrompt, resumeSessionID, model string) []string {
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
	if m := strings.TrimSpace(model); m != "" {
		args = append(args, "--model", m)
	}
	if sid := strings.TrimSpace(resumeSessionID); sid != "" {
		args = append(args, "--resume", sid)
	}
	return args
}

func (d *CodeBuddyDriver) RunTurn(ctx context.Context, req TurnRequest, sink EventSink) (TurnOutcome, error) {
	bin, liteWb, err := d.resolveBinary()
	if err != nil {
		return TurnOutcome{}, err
	}
	env, _, err := buildEngineEnv(req.CredentialMode, req.ProfileDir, "codebuddy")
	if err != nil {
		return TurnOutcome{}, err
	}
	if liteWb {
		env = append(env, "CODEBUDDY_FORCE_LITE_WB_BUNDLE=1")
	}
	cwd, err := ResolveWorkingDir(req.ProfileDir, req.KnowledgeDir)
	if err != nil {
		return TurnOutcome{}, err
	}

	mcpCfgPath, removeCfg, err := writePrivateMcpConfigFile(req.ProfileDir, req.McpEndpointURL, req.McpBearerToken)
	if err != nil {
		return TurnOutcome{}, err
	}
	defer removeCfg()

	sysPrompt := BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt)
	args := buildCodeBuddyTurnArgs(mcpCfgPath, sysPrompt, req.RemoteSessionID, req.Model)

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
		parseClaudeStreamLine(line, &contentBuf, &reasonBuf, &streamedText, &outcome, sink)
	}
	waitErr := cmd.Wait()
	outcome.Content = strings.TrimSpace(contentBuf.String())
	outcome.Reasoning = strings.TrimSpace(reasonBuf.String())
	if ctx.Err() != nil {
		outcome.Interrupted = true
		return outcome, ErrInterrupted
	}
	if strings.Contains(outcome.Content, "Authentication required") || strings.Contains(outcome.Content, "Please use /login") {
		outcome.Content = ""
		return outcome, errors.New("WorkBuddy / CodeBuddy 尚未登录或登录态已过期，请点击登录授权后重试")
	}
	if (waitErr != nil || isErrResult) && outcome.Content == "" {
		return outcome, wrapSubprocessError(ErrProtocolFailed, stderrBuf, req.McpBearerToken)
	}
	return outcome, nil
}
