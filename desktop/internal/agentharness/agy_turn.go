package agentharness

import (
	"context"
	"strings"
	"sync"
	"time"
)

func (d *AntigravityDriver) RunTurn(ctx context.Context, req TurnRequest, sink EventSink) (TurnOutcome, error) {
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "agy")
	if err != nil {
		return TurnOutcome{}, err
	}
	env, _, err := buildEngineEnv(req.CredentialMode, req.ProfileDir, "agy")
	if err != nil {
		return TurnOutcome{}, err
	}
	cwd, err := ResolveWorkingDir(req.ProfileDir, req.KnowledgeDir)
	if err != nil {
		return TurnOutcome{}, err
	}

	procCtx, stopProc := context.WithCancel(context.Background())
	defer stopProc()
	stderrBuf := &limitedDiagBuf{}
	cmd := BuildCommand(procCtx, bin, "acp")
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
	var reapOnce sync.Once
	reapChild := func() {
		reapOnce.Do(func() {
			_ = in.Close()
			_ = out.Close()
			stopProc()
			guardCleanup()
			_ = cmd.Wait()
		})
	}
	defer reapChild()

	rpc := newStdioRPC(in, out)
	if err := rpc.call("initialize", map[string]any{
		"protocolVersion": 1,
		"clientInfo":      map[string]string{"name": "omnimail", "version": "1.0.0"},
		"capabilities":    map[string]any{"fs": map[string]bool{"readTextFile": true, "writeTextFile": false}},
	}, true, nil, nil); err != nil {
		reapChild()
		return TurnOutcome{}, wrapSubprocessError(err, stderrBuf, req.McpBearerToken)
	}
	sessionID, err := agyEnsureSession(rpc, req, cwd)
	if err != nil {
		reapChild()
		return TurnOutcome{}, wrapSubprocessError(err, stderrBuf, req.McpBearerToken)
	}

	outcome := TurnOutcome{RemoteSessionID: sessionID, ToolTraces: []ToolTraceItem{}}
	var contentBuf, reasonBuf strings.Builder

	cancelWatchDone := make(chan struct{})
	defer close(cancelWatchDone)
	go func() {
		select {
		case <-ctx.Done():
			_ = rpc.notify("session/cancel", map[string]string{"sessionId": sessionID}, true)
			time.AfterFunc(400*time.Millisecond, stopProc)
		case <-cancelWatchDone:
		}
	}()

	onEvent := func(msg rpcEnvelope) error {
		return handleAgyEnvelope(ctx, rpc, msg, req, cwd, &contentBuf, &reasonBuf, &outcome, sink)
	}

	var promptRes struct {
		StopReason string `json:"stopReason"`
		Text       string `json:"text"`
	}
	promptInput := req.Prompt
	if req.SkillPrompt != "" {
		promptInput = "[" + req.SkillID + "] " + req.SkillPrompt + "\n\n" + req.Prompt
	}
	promptBlocks, blockErr := agyPromptBlocks(promptInput, req.Images)
	if blockErr != nil {
		reapChild()
		return TurnOutcome{}, blockErr
	}
	pErr := rpc.call("session/prompt", map[string]any{
		"sessionId": sessionID,
		"prompt":    promptBlocks,
	}, true, &promptRes, onEvent)

	if contentBuf.Len() == 0 && promptRes.Text != "" {
		contentBuf.WriteString(promptRes.Text)
	}
	outcome.Content = strings.TrimSpace(contentBuf.String())
	outcome.Reasoning = strings.TrimSpace(reasonBuf.String())
	if ctx.Err() != nil || promptRes.StopReason == "cancelled" {
		outcome.Interrupted = true
		return outcome, ErrInterrupted
	}
	if pErr != nil {
		reapChild()
		return outcome, wrapSubprocessError(pErr, stderrBuf, req.McpBearerToken)
	}
	return outcome, nil
}
