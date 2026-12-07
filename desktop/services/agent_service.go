package services

import (
	"context"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
)

type SendAgentTurnRequest struct {
	SessionID        string                         `json:"sessionId"`
	Engine           string                         `json:"engine"`
	Model            string                         `json:"model,omitempty"`
	Prompt           string                         `json:"prompt"`
	SkillID          string                         `json:"skillId,omitempty"`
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
	mgr     *profilemgr.Manager
	mcpMgr  *mcpserver.Manager
	bus     *events.Bus
	app     *application.App
	win     *application.WebviewWindow
	drivers map[string]agentharness.Driver

	mu          sync.Mutex
	turnCancels map[string]context.CancelFunc
	logins      map[string]agentharness.LoginHandle
	traceBufs   map[string][]agentharness.ToolTraceItem
}

func NewAgentService(mgr *profilemgr.Manager, mcpMgr *mcpserver.Manager, bus *events.Bus) *AgentService {
	svc := &AgentService{
		mgr:    mgr,
		mcpMgr: mcpMgr,
		bus:    bus,
		drivers: map[string]agentharness.Driver{
			"codex":     agentharness.NewCodexDriver(),
			"codebuddy": agentharness.NewCodeBuddyDriver(),
			"claude":    agentharness.NewClaudeDriver(),
			"agy":       agentharness.NewAntigravityDriver(),
		},
		turnCancels: make(map[string]context.CancelFunc),
		logins:      make(map[string]agentharness.LoginHandle),
		traceBufs:   make(map[string][]agentharness.ToolTraceItem),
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

func (h agentLifecycleHook) OnSessionOpened(sess *profilemgr.Session) {
	if sess != nil && sess.DB != nil {
		agentharness.CleanupOrphanRunningTurns(sess.DB)
	}
}
func (h agentLifecycleHook) OnSessionClosing(_ *profilemgr.Session) {
	if h.svc != nil {
		h.svc.abortAllActive()
	}
}
func (h agentLifecycleHook) OnSettingsChanged(_ *profilemgr.Session, _ config.AppSettings) {}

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
	}
	logins := make([]agentharness.LoginHandle, 0, len(s.logins))
	for id, h := range s.logins {
		logins = append(logins, h)
		delete(s.logins, id)
	}
	s.traceBufs = make(map[string][]agentharness.ToolTraceItem)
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
	return out, nil
}

func (s *AgentService) StartEngineLogin(ctx context.Context, engine string) (EngineLoginStartDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return EngineLoginStartDTO{}, err
	}
	eng := strings.ToLower(strings.TrimSpace(engine))
	drv, ok := s.drivers[eng]
	if !ok {
		return EngineLoginStartDTO{}, apperr.New(apperr.CodeInvalidInput, "不支持的智能体引擎")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	openFn := func(authURL string) error {
		if s.app != nil {
			return s.app.Browser.OpenURL(authURL)
		}
		return nil
	}
	handle, err := drv.StartLogin(sess.Ctx, settings.AgentCredentialMode, sess.ProfileDir, openFn)
	if err != nil {
		return EngineLoginStartDTO{}, apperr.Wrap(apperr.CodeInternal, "启动智能体登录失败", err)
	}
	s.mu.Lock()
	s.logins[handle.ID()] = handle
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.logins, handle.ID())
		s.mu.Unlock()
	}()
	if waitErr := handle.Wait(); waitErr != nil && ctx.Err() == nil {
		return EngineLoginStartDTO{}, apperr.Wrap(apperr.CodeInternal, waitErr.Error(), waitErr)
	}
	return EngineLoginStartDTO{LoginID: handle.ID(), Engine: eng}, nil
}

func (s *AgentService) CancelEngineLogin(loginID string) error {
	id := strings.TrimSpace(loginID)
	s.mu.Lock()
	h, ok := s.logins[id]
	if ok {
		delete(s.logins, id)
	}
	s.mu.Unlock()
	if ok {
		h.Cancel()
	}
	return nil
}

func (s *AgentService) SyncWorkspaceContext(ctxSnapshot mcpserver.WorkspaceContextDTO) error {
	if sess, err := s.mgr.ActiveSession(); err == nil && s.mcpMgr != nil {
		s.mcpMgr.SyncWorkspaceContext(sess.Meta.ID, ctxSnapshot)
	}
	return nil
}
