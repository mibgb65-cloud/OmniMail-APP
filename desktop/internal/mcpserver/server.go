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
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

type Manager struct {
	mu           sync.Mutex
	profMgr      *profilemgr.Manager
	scheduler    *outbox.Scheduler
	bus          *events.Bus
	sessions     sync.Map
	clientPeers  sync.Map
	srv          *http.Server
	listener     net.Listener
	boundPort    int
	running      bool
	lastErr      string
	lastErrCode  string
	expiryCancel context.CancelFunc
	wakeWindowFn func()
	notifyFn     func(title, subtitle string)
}

func NewManager(profMgr *profilemgr.Manager, scheduler *outbox.Scheduler, bus *events.Bus) *Manager {
	return &Manager{profMgr: profMgr, scheduler: scheduler, bus: bus}
}

func (m *Manager) SetWindowWakeCallback(fn func()) {
	m.mu.Lock()
	m.wakeWindowFn = fn
	m.mu.Unlock()
}

func (m *Manager) SetNotificationCallback(fn func(title, subtitle string)) {
	m.mu.Lock()
	m.notifyFn = fn
	m.mu.Unlock()
}

func (m *Manager) EndpointURL(port int) string {
	if port <= 0 {
		port = config.DefaultMcpPort
	}
	return fmt.Sprintf("http://127.0.0.1:%d/mcp", port)
}

func (m *Manager) OnSessionOpened(sess *profilemgr.Session) {
	if sess != nil {
		_ = m.Reconcile(sess, config.LoadProfileSettings(sess.ProfileDir))
	}
}

func (m *Manager) OnSessionClosing(_ *profilemgr.Session) {
	// 注意：OnSessionClosing 在 profilemgr.Manager 持有互斥锁时同步调用，切勿同步回查 InspectActiveState。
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

func (m *Manager) Close() { m.stopListener() }

func (m *Manager) Reconcile(sess *profilemgr.Session, settings config.AppSettings) error {
	m.mu.Lock()
	if sess == nil || !settings.McpEnabled {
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
	if m.running && m.boundPort == port && m.listener != nil {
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
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		appErr := apperr.Wrap(apperr.CodeMcpPortInUse, fmt.Sprintf("本地端口 %d 已被占用，请更换其他空闲端口", port), err)
		m.lastErr, m.lastErrCode = appErr.Error(), apperr.CodeMcpPortInUse
		m.mu.Unlock()
		m.emitStatusChanged()
		return appErr
	}
	actualPort := port
	if tcpAddr, ok := ln.Addr().(*net.TCPAddr); ok && tcpAddr.Port > 0 {
		actualPort = tcpAddr.Port
	}
	srv := &http.Server{
		Addr: addr, Handler: m.buildHTTPHandler(actualPort),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	m.listener, m.srv, m.boundPort, m.running = ln, srv, actualPort, true
	m.lastErr, m.lastErrCode = "", ""
	m.ensureExpiryLoopLocked(sess)
	m.mu.Unlock()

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
	m.emitStatusChanged()
	return nil
}

func (m *Manager) ensureExpiryLoopLocked(sess *profilemgr.Session) {
	if m.expiryCancel != nil {
		m.expiryCancel()
		m.expiryCancel = nil
	}
	if sess == nil || sess.DB == nil {
		return
	}
	ctx, cancel := context.WithCancel(sess.Ctx)
	m.expiryCancel = cancel
	go m.runApprovalExpiryLoop(ctx, sess)
}

func (m *Manager) runApprovalExpiryLoop(ctx context.Context, sess *profilemgr.Session) {
	tk := time.NewTicker(5 * time.Second)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
			if ids, _ := ExpireOverdueApprovals(sess.DB, time.Now().UnixMilli()); len(ids) > 0 {
				for _, id := range ids {
					m.emitApprovalUpdated(id, "", ApprovalExpired, "")
				}
				m.emitStatusChanged()
			}
		}
	}
}

func (m *Manager) stopListener() {
	m.mu.Lock()
	m.stopListenerLocked()
	m.mu.Unlock()
}

func (m *Manager) stopListenerLocked() {
	if m.expiryCancel != nil {
		m.expiryCancel()
		m.expiryCancel = nil
	}
	m.sessions.Range(func(k, _ any) bool { m.sessions.Delete(k); return true })
	m.clientPeers.Range(func(k, _ any) bool { m.clientPeers.Delete(k); return true })
	srv, ln := m.srv, m.listener
	m.srv, m.listener, m.running, m.boundPort = nil, nil, false, 0
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = srv.Shutdown(ctx)
		cancel()
	} else if ln != nil {
		_ = ln.Close()
	}
}
