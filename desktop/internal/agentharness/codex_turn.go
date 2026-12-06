package agentharness

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"time"
)

func (d *CodexDriver) RunTurn(ctx context.Context, req TurnRequest, sink EventSink) (TurnOutcome, error) {
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "codex")
	if err != nil {
		return TurnOutcome{}, err
	}
	env, _, err := buildEngineEnv(req.CredentialMode, req.ProfileDir, "codex")
	if err != nil {
		return TurnOutcome{}, err
	}
	env = append(env, bearerEnvVarName+"="+req.McpBearerToken)
	cwd, err := ResolveWorkingDir(req.ProfileDir, req.KnowledgeDir)
	if err != nil {
		return TurnOutcome{}, err
	}

	procCtx, stopProc := context.WithCancel(context.Background())
	defer stopProc()
	stderrBuf := &limitedDiagBuf{}
	cmd := BuildCommand(procCtx, bin, codexTurnArgs(req.McpEndpointURL)...)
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
	if err := codexInit(rpc); err != nil {
		reapChild()
		return TurnOutcome{}, wrapSubprocessError(err, stderrBuf, req.McpBearerToken)
	}
	threadID, err := codexEnsureThread(rpc, req, cwd)
	if err != nil {
		reapChild()
		return TurnOutcome{}, wrapSubprocessError(err, stderrBuf, req.McpBearerToken)
	}

	acc := &codexTurnAccumulator{
		rpc:     rpc,
		sink:    sink,
		outcome: TurnOutcome{RemoteSessionID: threadID, ToolTraces: []ToolTraceItem{}},
	}
	var turnStart struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
	}
	turnParams := map[string]any{
		"threadId": threadID,
		"input":    []map[string]string{{"type": "text", "text": req.Prompt}},
	}
	if m := strings.TrimSpace(req.Model); m != "" {
		turnParams["model"] = m
	}
	if err := rpc.call("turn/start", turnParams, false, &turnStart, acc.handleMessage); err != nil {
		reapChild()
		return acc.outcome, wrapSubprocessError(err, stderrBuf, req.McpBearerToken)
	}
	activeTurnID := turnStart.Turn.ID

	cancelWatchDone := make(chan struct{})
	defer close(cancelWatchDone)
	go func() {
		select {
		case <-ctx.Done():
			if activeTurnID != "" {
				_ = rpc.sendRaw(map[string]any{
					"id": 999999, "method": "turn/interrupt",
					"params": map[string]string{"threadId": threadID, "turnId": activeTurnID},
				})
			}
			time.AfterFunc(400*time.Millisecond, stopProc)
		case <-cancelWatchDone:
		}
	}()

	for !acc.done {
		msg, rErr := rpc.readMessage()
		if rErr != nil {
			if ctx.Err() != nil {
				acc.outcome.Interrupted = true
				break
			}
			if errors.Is(rErr, io.EOF) && acc.contentBuf.Len() > 0 {
				break
			}
			reapChild()
			return acc.outcome, wrapSubprocessError(rErr, stderrBuf, req.McpBearerToken)
		}
		if err := acc.handleMessage(msg); err != nil {
			reapChild()
			return acc.outcome, wrapSubprocessError(err, stderrBuf, req.McpBearerToken)
		}
	}

	acc.outcome.Content = strings.TrimSpace(acc.contentBuf.String())
	acc.outcome.Reasoning = strings.TrimSpace(acc.reasonBuf.String())
	if ctx.Err() != nil || acc.outcome.Interrupted {
		acc.outcome.Interrupted = true
		return acc.outcome, ErrInterrupted
	}
	return acc.outcome, nil
}
