package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/musemail"
	"omnimail/internal/oauth"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/workbuddymail"
)

type Manager struct {
	AutomationCatalog automation.Catalog
	mu                sync.Mutex
	mailTokens        *oauth.TokenManager
	museMail          *musemail.Manager
	workBuddyMail     *workbuddymail.Manager
	bgWG              sync.WaitGroup
	profMgr           *profilemgr.Manager
	scheduler         *outbox.Scheduler
	bus               *events.Bus
	sessions          sync.Map
	clientPeers       sync.Map
	ephemeralKeys     sync.Map
	workspaceCtx      sync.Map
	mailNav           sync.Map // requestID → *pendingMailNavigation
	srv               *http.Server
	listener          net.Listener
	boundPort         int
	internalOnly      bool
	running           bool
	lastErr           string
	lastErrCode       string
	expiryCancel      context.CancelFunc
	wakeWindowFn      func()
	notifyFn          func(title, subtitle string)
	syncTriggerFn     func(accountID string)
}

func NewManager(profMgr *profilemgr.Manager, scheduler *outbox.Scheduler, bus *events.Bus) *Manager {
	return &Manager{profMgr: profMgr, scheduler: scheduler, bus: bus}
}

func (m *Manager) EndpointURL(port int) string {
	if port <= 0 {
		port = config.DefaultMcpPort
	}
	return fmt.Sprintf("http://127.0.0.1:%d/mcp", port)
}

func (m *Manager) OnSessionOpened(sess *profilemgr.Session) {
	if sess == nil || sess.Ctx == nil || sess.Ctx.Err() != nil {
		return
	}
	if active, _, locked := m.profMgr.InspectActiveState(); locked || active != sess {
		return
	}
	_ = m.Reconcile(sess, config.LoadProfileSettings(sess.ProfileDir))
}

func (m *Manager) OnSessionClosing(sess *profilemgr.Session) {
	// 注意：OnSessionClosing 在 profilemgr.Manager 持有互斥锁时同步调用，切勿同步回查 InspectActiveState。
	m.clearEphemeralLeases()
	if sess != nil {
		m.workspaceCtx.Delete(sess.Meta.ID)
	}
	m.stopListener()
	if m.bus != nil {
		m.bus.Emit(events.McpStatusChanged, events.McpStatusChangedPayload{
			Enabled: false, Running: false, Port: config.DefaultMcpPort, EndpointURL: m.EndpointURL(config.DefaultMcpPort),
		})
	}
}

func (m *Manager) OnSettingsChanged(sess *profilemgr.Session, next config.AppSettings) {
	_ = m.Reconcile(sess, next)
}

func (m *Manager) Close() {
	m.clearEphemeralLeases()
	m.stopListener()
	m.bgWG.Wait()
}

func (m *Manager) Reconcile(sess *profilemgr.Session, settings config.AppSettings) error {
	m.mu.Lock()
	if sess == nil {
		m.clearEphemeralLeases()
		m.stopListenerLocked()
		m.lastErr, m.lastErrCode = "", ""
		m.mu.Unlock()
		m.emitStatusChanged()
		return nil
	}
	if !settings.McpEnabled {
		if m.hasActiveEphemeralLeases() {
			if m.running && m.listener != nil && m.boundPort > 0 {
				m.internalOnly = true
				m.ensureExpiryLoopLocked(sess)
				m.lastErr, m.lastErrCode = "", ""
				m.mu.Unlock()
				m.emitStatusChanged()
				return nil
			}
			_, err := m.bindListenerLocked(sess, "127.0.0.1:0", 0, true)
			m.mu.Unlock()
			m.emitStatusChanged()
			return err
		}
		m.stopListenerLocked()
		m.lastErr, m.lastErrCode = "", ""
		m.mu.Unlock()
		m.emitStatusChanged()
		return nil
	}
	port := settings.McpPort
	if config.ValidateMcpPort(port) != nil {
		port = config.DefaultMcpPort
	}
	if m.running && m.boundPort == port && !m.internalOnly && m.listener != nil {
		m.ensureExpiryLoopLocked(sess)
		m.mu.Unlock()
		m.emitStatusChanged()
		return nil
	}
	m.stopListenerLocked()
	addr, err := FormatLoopbackListenAddr(port)
	if err != nil {
		m.lastErr, m.lastErrCode = err.Error(), apperr.CodeInvalidInput
		m.mu.Unlock()
		m.emitStatusChanged()
		return err
	}
	_, bErr := m.bindListenerLocked(sess, addr, port, false)
	m.mu.Unlock()
	m.emitStatusChanged()
	return bErr
}

func (m *Manager) ensureInternalListener(sess *profilemgr.Session) (int, error) {
	settings := config.LoadProfileSettings(sess.ProfileDir)
	m.mu.Lock()
	defer m.mu.Unlock()
	if settings.McpEnabled && !settings.McpPaused && m.running && m.listener != nil && m.boundPort > 0 {
		m.ensureExpiryLoopLocked(sess)
		return m.boundPort, nil
	}
	if m.running && m.listener != nil && m.boundPort > 0 {
		m.ensureExpiryLoopLocked(sess)
		return m.boundPort, nil
	}
	return m.bindListenerLocked(sess, "127.0.0.1:0", 0, true)
}

func (m *Manager) bindListenerLocked(sess *profilemgr.Session, addr string, requestedPort int, internalOnly bool) (int, error) {
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		appErr := apperr.Wrap(apperr.CodeMcpPortInUse, fmt.Sprintf("本地端口 %d 已被占用，请更换其他空闲端口", requestedPort), err)
		m.lastErr, m.lastErrCode = appErr.Error(), apperr.CodeMcpPortInUse
		return 0, appErr
	}
	actualPort := requestedPort
	if tcpAddr, ok := ln.Addr().(*net.TCPAddr); ok && tcpAddr.Port > 0 {
		actualPort = tcpAddr.Port
	}
	srv := &http.Server{
		Addr: addr, Handler: m.buildHTTPHandler(actualPort),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 3 * time.Minute, IdleTimeout: 60 * time.Second,
	}
	m.listener, m.srv, m.boundPort, m.internalOnly, m.running = ln, srv, actualPort, internalOnly, true
	m.lastErr, m.lastErrCode = "", ""
	m.ensureExpiryLoopLocked(sess)
	go func(s *http.Server, l net.Listener) {
		if sErr := s.Serve(l); sErr != nil && !errors.Is(sErr, http.ErrServerClosed) {
			m.mu.Lock()
			if m.srv == s {
				m.running, m.lastErr, m.lastErrCode = false, sErr.Error(), apperr.CodeInternal
			}
			m.mu.Unlock()
			m.emitStatusChanged()
		}
	}(srv, ln)
	return actualPort, nil
}
