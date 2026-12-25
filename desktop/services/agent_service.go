package services

import (
	"context"
	"database/sql"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mcpserver"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

type SendAgentTurnRequest struct {
	ApprovalMode     string                         `json:"approvalMode,omitempty"`
	SubmissionID     string                         `json:"submissionId,omitempty"`
	IncludeChat      bool                           `json:"includeChat,omitempty"`
	Effort           string                         `json:"effort,omitempty"`
	SessionID        string                         `json:"sessionId"`
	Engine           string                         `json:"engine"`
	Model            string                         `json:"model,omitempty"`
	Prompt           string                         `json:"prompt"`
	SkillID          string                         `json:"skillId,omitempty"`
	PinWorkspace     bool                           `json:"pinWorkspace,omitempty"`
	WorkspaceContext *mcpserver.WorkspaceContextDTO `json:"workspaceContext,omitempty"`
}

type SendAgentTurnResponse struct {
	Session       agentharness.AgentSessionDTO `json:"session"`
	UserTurn      agentharness.AgentTurnDTO    `json:"userTurn"`
	AssistantTurn agentharness.AgentTurnDTO    `json:"assistantTurn"`
}

type EngineLoginStartDTO struct {
	LoginID string `json:"loginId"`
	Engine  string `json:"engine"`
}

type AgentService struct {
	omniReads       omniagent.WorkspaceReads
	automationSync  SyncDriver
	automationToast func(*profilemgr.Session, string, string, string)
	recoveredDB     *sql.DB
	automationDB    *sql.DB
	automationDone  chan struct{}
	automationWake  chan struct{}
	maintenance     map[string]bool
	mgr             *profilemgr.Manager
	mcpMgr          *mcpserver.Manager
	bus             *events.Bus
	app             *application.App
	win             *application.WebviewWindow
	drivers         map[string]agentharness.Driver

	mu            sync.Mutex
	controls      map[string]turnControl
	submitMu      sync.Mutex
	turnCancels   map[string]context.CancelFunc
	logins        map[string]activeLoginEntry
	traceBufs     map[string][]agentharness.ToolTraceItem
	permWaiters   map[string]*pendingPermWaiter
	sessionGrants map[string]bool
}

func NewAgentService(mgr *profilemgr.Manager, mcpMgr *mcpserver.Manager, bus *events.Bus) *AgentService {
	svc := &AgentService{
		maintenance: map[string]bool{},
		mgr:         mgr,
		mcpMgr:      mcpMgr,
		bus:         bus,
		drivers: map[string]agentharness.Driver{
			"codex":     agentharness.NewCodexDriver(),
			"codebuddy": agentharness.NewCodeBuddyDriver(),
			"claude":    agentharness.NewClaudeDriver(),
			"agy":       agentharness.NewAntigravityDriver(),
		},
		controls:      make(map[string]turnControl),
		turnCancels:   make(map[string]context.CancelFunc),
		logins:        make(map[string]activeLoginEntry),
		traceBufs:     make(map[string][]agentharness.ToolTraceItem),
		permWaiters:   make(map[string]*pendingPermWaiter),
		sessionGrants: make(map[string]bool),
	}
	if bus != nil {
		bus.Subscribe(svc.onBusEvent)
	}
	return svc
}

func AttachAgentRuntime(s *AgentService, app *application.App, win *application.WebviewWindow) {
	if s != nil {
		s.app, s.win = app, win
	}
}

type agentLifecycleHook struct{ svc *AgentService }

// 工作空间打开通知可能晚于用户第一次提交。恢复和首次提交共用同一把锁。
func (s *AgentService) recoverLocked(sess *profilemgr.Session) {
	if s.recoveredDB == sess.DB || sess.Ctx.Err() != nil {
		return
	}
	omniagent.Recover(sess.DB)
	agentharness.CleanupOrphanRunningTurns(sess.DB)
	s.recoveredDB = sess.DB
}

func (h agentLifecycleHook) OnSessionOpened(sess *profilemgr.Session) {
	if sess != nil && sess.DB != nil {
		h.svc.submitMu.Lock()
		h.svc.recoverLocked(sess)
		h.svc.submitMu.Unlock()
		h.svc.startAutomations(sess)
		go h.svc.watchOmni(sess)
	}
}
func (h agentLifecycleHook) OnSessionClosing(sess *profilemgr.Session) {
	if h.svc != nil {
		h.svc.abortAllActive()
		h.svc.omniReads.Clear()
		h.svc.waitAutomationClose(sess)
	}
}
func (h agentLifecycleHook) OnSettingsChanged(sess *profilemgr.Session, _ config.AppSettings) {
	h.svc.recheckOmni(sess)
}

func RegisterAgentLifecycleHook(mgr *profilemgr.Manager, s *AgentService) {
	if mgr != nil && s != nil {
		mgr.RegisterHook(agentLifecycleHook{svc: s})
	}
}

func (s *AgentService) abortAllActive() {
	s.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(s.turnCancels))
	for id, fn := range s.turnCancels {
		cancels = append(cancels, fn)
		delete(s.turnCancels, id)
		delete(s.controls, id)
	}
	logins := make([]agentharness.LoginHandle, 0, len(s.logins))
	for id, entry := range s.logins {
		logins = append(logins, entry.handle)
		delete(s.logins, id)
	}
	s.traceBufs = make(map[string][]agentharness.ToolTraceItem)
	s.permWaiters = make(map[string]*pendingPermWaiter)
	s.sessionGrants = make(map[string]bool)
	s.mu.Unlock()
	for _, fn := range cancels {
		fn()
	}
	for _, h := range logins {
		h.Cancel()
	}
}

func (s *AgentService) ProbeEngines(ctx context.Context) ([]agentharness.EngineStatusDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	order := []string{"codex", "codebuddy", "claude", "agy"}
	out := make([]agentharness.EngineStatusDTO, len(order))
	var wg sync.WaitGroup
	for idx, id := range order {
		drv := s.drivers[id]
		wg.Add(1)
		go func(i int, d agentharness.Driver) {
			defer wg.Done()
			st, _ := d.Probe(ctx, settings.AgentCredentialMode, sess.ProfileDir)
			out[i] = st
		}(idx, drv)
	}
	wg.Wait()
	return append([]agentharness.EngineStatusDTO{omniagent.Probe(sess, settings)}, out...), nil
}

func (s *AgentService) SyncWorkspaceContext(ctxSnapshot mcpserver.WorkspaceContextDTO) error {
	if err := ctxSnapshot.Validate(); err != nil {
		return err
	}
	if sess, err := s.mgr.ActiveSession(); err == nil && s.mcpMgr != nil {
		if ctxSnapshot.ProfileID != "" && ctxSnapshot.ProfileID != sess.Meta.ID {
			return apperr.New(apperr.CodeMcpProfileInactive, "工作空间已切换")
		}
		ctxSnapshot.References = nil
		s.mcpMgr.SyncWorkspaceContext(sess.Meta.ID, ctxSnapshot)
	}
	return nil
}
