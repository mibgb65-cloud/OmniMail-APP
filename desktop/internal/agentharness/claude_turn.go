package agentharness

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"
)

func buildClaudeTurnArgs(mcpConfigPath, sysPrompt, resumeSessionID, model string) []string {
	args := []string{
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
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

func (d *ClaudeDriver) RunTurn(ctx context.Context, req TurnRequest, sink EventSink) (TurnOutcome, error) {
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "claude")
	if err != nil {
		return TurnOutcome{}, err
	}
	env, _, err := buildEngineEnv(req.CredentialMode, req.ProfileDir, "claude")
	if err != nil {
		return TurnOutcome{}, err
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
	args := buildClaudeTurnArgs(mcpCfgPath, sysPrompt, req.RemoteSessionID, req.Model)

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
	streamedText := false

	scanner := bufio.NewScanner(io.LimitReader(out, 32<<20))
	scanner.Buffer(make([]byte, 8192), 2<<20)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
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
	if waitErr != nil && outcome.Content == "" {
		return outcome, wrapSubprocessError(ErrProtocolFailed, stderrBuf, req.McpBearerToken)
	}
	return outcome, nil
}

func parseClaudeStreamLine(line []byte, contentBuf, reasonBuf *strings.Builder, streamedText *bool, outcome *TurnOutcome, sink EventSink) {
	var base struct {
		Type      string `json:"type"`
		SessionID string `json:"session_id"`
		Result    string `json:"result"`
		Event     struct {
			Type  string `json:"type"`
			Delta struct {
				Type     string `json:"type"`
				Text     string `json:"text"`
				Thinking string `json:"thinking"`
			} `json:"delta"`
		} `json:"event"`
		Message struct {
			Content []struct {
				Type     string `json:"type"`
				Text     string `json:"text"`
				Thinking string `json:"thinking"`
				Name     string `json:"name"`
			} `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &base) != nil {
		return
	}
	if base.SessionID != "" {
		outcome.RemoteSessionID = base.SessionID
	}
	switch base.Type {
	case "stream_event":
		switch base.Event.Delta.Type {
		case "text_delta":
			if base.Event.Delta.Text != "" {
				*streamedText = true
				contentBuf.WriteString(base.Event.Delta.Text)
				if sink != nil {
					sink.OnTextDelta(base.Event.Delta.Text)
				}
			}
		case "thinking_delta":
			if base.Event.Delta.Thinking != "" {
				reasonBuf.WriteString(base.Event.Delta.Thinking)
				if sink != nil {
					sink.OnReasoningDelta(base.Event.Delta.Thinking)
				}
			}
		}
	case "assistant":
		for _, blk := range base.Message.Content {
			switch blk.Type {
			case "text":
				if !*streamedText && blk.Text != "" {
					contentBuf.WriteString(blk.Text)
					if sink != nil {
						sink.OnTextDelta(blk.Text)
					}
				}
			case "thinking":
				if reasonBuf.Len() == 0 && blk.Thinking != "" {
					reasonBuf.WriteString(blk.Thinking)
					if sink != nil {
						sink.OnReasoningDelta(blk.Thinking)
					}
				}
			case "tool_use":
				if blk.Name != "" {
					tr := ToolTraceItem{ToolName: strings.TrimPrefix(blk.Name, "mcp__omnimail__"), Summary: "工具协同调用", Status: "allowed"}
					outcome.ToolTraces = append(outcome.ToolTraces, tr)
					if sink != nil {
						sink.OnToolTrace(tr)
					}
				}
			}
		}
	case "result":
		if contentBuf.Len() == 0 && base.Result != "" {
			contentBuf.WriteString(base.Result)
		}
	}
}
