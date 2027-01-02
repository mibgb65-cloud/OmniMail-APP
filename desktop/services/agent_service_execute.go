package services

import (
	"context"
	"errors"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
)

func (s *AgentService) executeTurnAsync(turnCtx context.Context, cancel context.CancelFunc,
	sess *profilemgr.Session, drv agentharness.Driver, agSess agentharness.AgentSessionDTO,
	turnID, modelID, effort, prompt, skillID, skillPrompt string, settings config.AppSettings, workspace *mcpserver.WorkspaceContextDTO,
	images []agentharness.ImageAttachment, advancedPermissions bool,
) (string, error) {
	started := time.Now()
	finish := func() {
		cancel()
		s.mu.Lock()
		delete(s.turnCancels, turnID)
		if done := s.controls[turnID].done; done != nil {
			close(done)
		}
		delete(s.controls, turnID)
		delete(s.traceBufs, turnID)
		s.mu.Unlock()
	}

	endpointURL, bearerToken, _, revoke, lErr := s.mcpMgr.IssueWorkspaceLease(sess, drv.ID(), agSess.ID, turnID, workspace)
	if lErr != nil {
		_ = agentharness.UpdateTurnOutcome(sess.DB, turnID, "", "", nil, "failed")
		finish()
		s.emitTurnDelta(sess.Meta.ID, agSess.ID, turnID, drv.ID(), "failed", "", "", "", apperr.MessageOf(lErr, "无法启动智能体工作会话，请稍后重试"), 0)
		return "failed", lErr
	}

	sink := &serviceTurnSink{svc: s, db: sess.DB, profileID: sess.Meta.ID, sessionID: agSess.ID, turnID: turnID, engine: drv.ID()}
	sink.background = workspace != nil && workspace.Automated
	s.emitTurnDelta(sess.Meta.ID, agSess.ID, turnID, drv.ID(), "running", "", "", "", "", 0)

	var last agentharness.CodexProgress
	outcome, runErr := drv.RunTurn(turnCtx, agentharness.TurnRequest{
		SessionID: agSess.ID, TurnID: turnID, RemoteSessionID: agSess.RemoteSessionID, Model: modelID,
		Effort:     effort,
		OnProgress: func(progress agentharness.CodexProgress) { last = progress; sink.emitActivity(nil, &progress) },
		OnCatalogReady: func(catalog func(context.Context) ([]agentharness.McpServerInfo, error)) {
			s.mu.Lock()
			defer s.mu.Unlock()
			if c, ok := s.controls[turnID]; ok {
				c.catalog = catalog
				s.controls[turnID] = c
			}
		},
		OnSteerReady: func(steer func(context.Context, string) error) {
			s.mu.Lock()
			defer s.mu.Unlock()
			if c, ok := s.controls[turnID]; ok {
				c.steer = steer
				s.controls[turnID] = c
			}
		},
		Prompt: prompt, SkillID: skillID, SkillPrompt: skillPrompt,
		Images: images, AdvancedPermissions: advancedPermissions,
		CredentialMode: settings.AgentCredentialMode, ProfileDir: sess.ProfileDir,
		KnowledgeDir: settings.AgentKnowledgeDir, McpEndpointURL: endpointURL, McpBearerToken: bearerToken,
	}, sink)

	traces := s.mergeRecordedTraces(turnID, outcome.ToolTraces)
	status, errMsg := "completed", ""
	if turnCtx.Err() != nil || errors.Is(runErr, agentharness.ErrInterrupted) || outcome.Interrupted {
		status = "interrupted"
		if errors.Is(turnCtx.Err(), context.DeadlineExceeded) {
			status, runErr = "failed", turnCtx.Err()
		}
	} else if runErr != nil {
		status, errMsg = "failed", apperr.MessageOf(runErr, "智能体执行失败，请稍后重试")
	}
	if outcome.RemoteSessionID != "" && outcome.RemoteSessionID != agSess.RemoteSessionID {
		_, _ = sess.DB.Exec(`UPDATE agent_sessions SET remote_session_id=?,kb_dir=? WHERE id=?`, outcome.RemoteSessionID, settings.AgentKnowledgeDir, agSess.ID)
	}
	if sink.background && status == "failed" && outcome.Content == "" {
		outcome.Content = errMsg
	}
	if err := agentharness.UpdateTurnOutcome(sess.DB, turnID, outcome.Content, outcome.Reasoning, traces, status); err != nil {
		status, errMsg = "failed", "无法保存本轮回复"
	}
	_ = agentharness.SaveProgress(sess.DB, turnID, last)
	// 终态事件会触发下一条排队任务，先释放当前会话。
	revoke()
	finish()
	s.emitTurnDelta(sess.Meta.ID, agSess.ID, turnID, drv.ID(), status, "", "", outcome.RemoteSessionID, errMsg, time.Since(started).Milliseconds())
	return status, runErr
}
