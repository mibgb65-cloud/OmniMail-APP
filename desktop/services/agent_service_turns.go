package services

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

func (s *AgentService) InspectKnowledgeDirectory() (agentharness.KnowledgeScanDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return agentharness.KnowledgeScanDTO{}, err
	}
	return agentharness.ScanKnowledgeDirectory(config.LoadProfileSettings(sess.ProfileDir).AgentKnowledgeDir)
}

func (s *AgentService) ListSessions(engine string) ([]agentharness.AgentSessionDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return agentharness.ListSessions(sess.DB, engine)
}

func (s *AgentService) PickKnowledgeDirectory() (agentharness.KnowledgeScanDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return agentharness.KnowledgeScanDTO{}, err
	}
	if s.app == nil {
		return agentharness.KnowledgeScanDTO{}, apperr.New(apperr.CodeInternal, "当前不处于桌面窗口环境")
	}
	dlg := s.app.Dialog.OpenFile().SetTitle("选择只读知识库文件夹").CanChooseFiles(false).CanChooseDirectories(true)
	if s.win != nil {
		dlg.AttachToWindow(s.win)
	}
	picked, err := dlg.PromptForSingleSelection()
	if err != nil || strings.TrimSpace(picked) == "" {
		return agentharness.ScanKnowledgeDirectory(config.LoadProfileSettings(sess.ProfileDir).AgentKnowledgeDir)
	}
	validDir, vErr := config.ValidateAgentKnowledgeDir(picked)
	if vErr != nil {
		return agentharness.KnowledgeScanDTO{}, vErr
	}
	if _, err := s.mgr.UpdateSessionSettings(sess, config.AppSettingsPatch{AgentKnowledgeDir: &validDir}); err != nil {
		return agentharness.KnowledgeScanDTO{}, err
	}
	return agentharness.ScanKnowledgeDirectory(validDir)
}

func (s *AgentService) CreateSession(engine string) (agentharness.AgentSessionDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return agentharness.AgentSessionDTO{}, err
	}
	eng := strings.ToLower(strings.TrimSpace(engine))
	if s.drivers[eng] == nil {
		return agentharness.AgentSessionDTO{}, apperr.New(apperr.CodeInvalidInput, "不支持的本地智能体引擎")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	return agentharness.CreateSession(sess.DB, eng, "新建智能体会话", settings.AgentKnowledgeDir)
}

func (s *AgentService) GetSessionTurns(sessionID string) ([]agentharness.AgentTurnDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return s.loadReconciledTurns(sess.DB, sessionID)
}

func (s *AgentService) DeleteSession(sessionID string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return agentharness.DeleteSession(sess.DB, sessionID)
}

func (s *AgentService) CancelTurn(turnID string) error {
	id := strings.TrimSpace(turnID)
	if id == "" {
		return nil
	}
	s.mu.Lock()
	cancel, ok := s.turnCancels[id]
	if ok {
		delete(s.turnCancels, id)
	}
	s.mu.Unlock()
	if ok {
		cancel()
	}
	return nil
}

func (s *AgentService) SendTurn(ctx context.Context, req SendAgentTurnRequest) (SendAgentTurnResponse, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return SendAgentTurnResponse{}, err
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" || utf8.RuneCountInString(prompt) > 16000 {
		return SendAgentTurnResponse{}, apperr.New(apperr.CodeInvalidInput, "请输入 1~16000 字符的指令")
	}
	eng := strings.ToLower(strings.TrimSpace(req.Engine))
	drv, ok := s.drivers[eng]
	if !ok {
		return SendAgentTurnResponse{}, apperr.New(apperr.CodeInvalidInput, "不支持的本地智能体引擎")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if req.WorkspaceContext != nil && s.mcpMgr != nil {
		s.mcpMgr.SyncWorkspaceContext(sess.Meta.ID, *req.WorkspaceContext)
	}
	agSess, err := ensureAgentSessionForTurn(sess, req.SessionID, eng, prompt, settings.AgentKnowledgeDir)
	if err != nil {
		return SendAgentTurnResponse{}, err
	}
	for _, oldID := range agentharness.InterruptRunningTurnsInSession(sess.DB, agSess.ID) {
		_ = s.CancelTurn(oldID)
	}

	skillID, skillPrompt := resolveSkillInstruction(settings.AgentKnowledgeDir, req.SkillID, prompt)
	userTurn, err := agentharness.InsertTurn(sess.DB, agentharness.AgentTurnDTO{
		SessionID: agSess.ID, Role: "user", SkillID: skillID, Content: prompt, Status: "completed",
	})
	if err != nil {
		return SendAgentTurnResponse{}, err
	}
	asstTurn, err := agentharness.InsertTurn(sess.DB, agentharness.AgentTurnDTO{
		SessionID: agSess.ID, Role: "assistant", SkillID: skillID, Content: "", Status: "running",
	})
	if err != nil {
		return SendAgentTurnResponse{}, err
	}

	go s.executeTurnAsync(sess, drv, agSess, asstTurn.ID, prompt, skillID, skillPrompt, settings)
	return SendAgentTurnResponse{Session: agSess, UserTurn: userTurn, AssistantTurn: asstTurn}, nil
}

func (s *AgentService) executeTurnAsync(
	sess *profilemgr.Session, drv agentharness.Driver, agSess agentharness.AgentSessionDTO,
	turnID, prompt, skillID, skillPrompt string, settings config.AppSettings,
) {
	started := time.Now()
	turnCtx, cancel := context.WithCancel(sess.Ctx)
	s.mu.Lock()
	s.turnCancels[turnID] = cancel
	s.traceBufs[turnID] = []agentharness.ToolTraceItem{}
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.turnCancels, turnID)
		delete(s.traceBufs, turnID)
		s.mu.Unlock()
	}()

	endpointURL, bearerToken, _, revoke, lErr := s.mcpMgr.IssueInternalAgentTurnLease(sess, drv.ID(), agSess.ID, turnID)
	if lErr != nil {
		_ = agentharness.UpdateTurnOutcome(sess.DB, turnID, "", "", nil, "failed")
		s.emitTurnDelta(sess.Meta.ID, agSess.ID, turnID, drv.ID(), "failed", "", "", "", lErr.Error(), 0)
		return
	}
	defer revoke()

	sink := &serviceTurnSink{svc: s, profileID: sess.Meta.ID, sessionID: agSess.ID, turnID: turnID, engine: drv.ID()}
	s.emitTurnDelta(sess.Meta.ID, agSess.ID, turnID, drv.ID(), "running", "", "", "", "", 0)

	outcome, runErr := drv.RunTurn(turnCtx, agentharness.TurnRequest{
		SessionID: agSess.ID, TurnID: turnID, RemoteSessionID: agSess.RemoteSessionID,
		Prompt: prompt, SkillID: skillID, SkillPrompt: skillPrompt,
		CredentialMode: settings.AgentCredentialMode, ProfileDir: sess.ProfileDir,
		KnowledgeDir: settings.AgentKnowledgeDir, McpEndpointURL: endpointURL, McpBearerToken: bearerToken,
	}, sink)

	traces := s.mergeRecordedTraces(turnID, outcome.ToolTraces)
	status, errMsg := "completed", ""
	if errors.Is(runErr, agentharness.ErrInterrupted) || outcome.Interrupted {
		status = "interrupted"
	} else if runErr != nil {
		status, errMsg = "failed", runErr.Error()
	}
	if outcome.RemoteSessionID != "" && outcome.RemoteSessionID != agSess.RemoteSessionID {
		_ = agentharness.UpdateSessionMeta(sess.DB, agSess.ID, agSess.Title, outcome.RemoteSessionID, settings.AgentKnowledgeDir)
	}
	_ = agentharness.UpdateTurnOutcome(sess.DB, turnID, outcome.Content, outcome.Reasoning, traces, status)
	s.emitTurnDelta(sess.Meta.ID, agSess.ID, turnID, drv.ID(), status, "", "", outcome.RemoteSessionID, errMsg, time.Since(started).Milliseconds())
}
