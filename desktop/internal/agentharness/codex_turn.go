package agentharness

import (
	"context"
	"strings"
	"sync"
	"time"
)

func (d *CodexDriver) RunTurn(ctx context.Context, req TurnRequest, sink EventSink) (result TurnOutcome, runErr error) {
	// 中断也可能先于 initialize 或 turn/start 的响应。
	defer func() {
		if ctx.Err() != nil {
			result.Interrupted = true
			runErr = ErrInterrupted
		}
	}()
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "codex")
	if err != nil {
		return TurnOutcome{}, err
	}
	env, err := buildCodexEnv(req.CredentialMode, req.ProfileDir)
	if err != nil {
		return TurnOutcome{}, err
	}
	env = append(env, bearerEnvVarName+"="+req.McpBearerToken)
	cwd, err := ResolveWorkingDir(req.ProfileDir, req.KnowledgeDir)
	if err != nil {
		return TurnOutcome{}, err
	}
	imagePaths, cleanupImages, err := writeTurnImageFiles(req.ProfileDir, req.Images)
	if err != nil {
		return TurnOutcome{}, err
	}
	defer cleanupImages()

	procCtx, stopProc := context.WithCancel(context.Background())
	stopStartup := context.AfterFunc(ctx, stopProc)
	defer stopStartup()
	defer stopProc()
	stderrBuf := &limitedDiagBuf{}
	cmd := BuildCommand(procCtx, bin, codexTurnArgs(req.McpEndpointURL, req.AdvancedPermissions)...)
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
	acc := &codexTurnAccumulator{
		notify:              req.OnProgress,
		advancedPermissions: req.AdvancedPermissions,
		ctx:                 ctx,
		profileDir:          req.ProfileDir,
		workDir:             cwd,
		rpc:                 rpc,
		sink:                sink,
		outcome:             TurnOutcome{RemoteSessionID: req.RemoteSessionID, ToolTraces: []ToolTraceItem{}},
	}
	acc.connecting("connect")
	if err := codexInit(rpc); err != nil {
		reapChild()
		return TurnOutcome{}, wrapSubprocessError(err, stderrBuf, req.McpBearerToken, codexOpenAIKey(env))
	}
	if req.SkillID != "" {
		acc.connecting("skill")
	}
	input, err := codexTurnInput(rpc, req, cwd, imagePaths)
	if err != nil {
		return TurnOutcome{}, err
	}
	if req.RemoteSessionID != "" {
		acc.connecting("resume")
	} else {
		acc.connecting("start")
	}
	threadID, err := codexEnsureThread(rpc, req, cwd, acc.handleStartup)
	if err != nil {
		reapChild()
		return TurnOutcome{}, wrapSubprocessError(err, stderrBuf, req.McpBearerToken, codexOpenAIKey(env))
	}
	acc.outcome.RemoteSessionID = threadID
	acc.connecting("tools")
	var turnStart struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
	}
	turnParams := map[string]any{
		"threadId": threadID,
		"input":    input,
	}
	if m := strings.TrimSpace(req.Model); m != "" {
		turnParams["model"] = m
	}
	if req.Effort != "" {
		if !ValidEffort(req.Effort) {
			return acc.outcome, ErrProtocolFailed
		}
		turnParams["effort"] = strings.TrimSpace(req.Effort)
	}
	if err := rpc.call("turn/start", turnParams, false, &turnStart, acc.handleMessage); err != nil {
		reapChild()
		return acc.outcome, wrapSubprocessError(err, stderrBuf, req.McpBearerToken, codexOpenAIKey(env))
	}
	activeTurnID := turnStart.Turn.ID
	if activeTurnID == "" || acc.activeID != "" && acc.activeID != activeTurnID {
		return acc.outcome, ErrProtocolFailed
	}
	acc.activeID = activeTurnID
	stopStartup()
	control := &codexControl{rpc: rpc, threadID: threadID, turnID: activeTurnID}
	defer control.finish()
	acc.progress.ConnectionStage = ""
	if req.OnCatalogReady != nil && !acc.done {
		req.OnCatalogReady(control.listMcpServers)
	}
	if req.OnSteerReady != nil && !acc.done {
		req.OnSteerReady(control.steer)
		acc.progress.CanSteer = true
	}
	if !acc.done {
		acc.report()
	}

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

			reapChild()
			return acc.outcome, wrapSubprocessError(rErr, stderrBuf, req.McpBearerToken, codexOpenAIKey(env))
		}
		if msg.Method == "" {
			control.resolve(msg)
			continue
		}
		if err := acc.handleMessage(msg); err != nil {
			reapChild()
			return acc.outcome, wrapSubprocessError(err, stderrBuf, req.McpBearerToken, codexOpenAIKey(env))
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
