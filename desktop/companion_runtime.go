package main

import (
	"context"
	"time"

	"omnimail/internal/profilemgr"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// 除启动时绑定的 profiles，窗口及其快照只在原生 UI 线程访问。
type agentCompanion struct {
	profiles       *profilemgr.Manager
	window         *application.WebviewWindow
	owner          context.Context
	unwatch        func() bool
	frame          *CompanionFrame
	revision       int64
	ready, visible bool
	startup        *time.Timer
}

func (c *agentCompanion) clear() {
	if c.startup != nil {
		c.startup.Stop()
		c.startup = nil
	}
	c.unwatch()
	c.window, c.frame, c.owner, c.unwatch = nil, nil, nil, nil
	c.ready, c.visible = false, false
}

func (c *agentCompanion) dispose() {
	if c.window == nil {
		return
	}
	w := c.window
	c.clear()
	w.Hide()
	w.Close()
}

func (c *agentCompanion) publish() {
	if c.window == nil || !c.ready || c.frame == nil || c.owner.Err() != nil {
		return
	}
	c.window.DispatchWailsEvent(&application.CustomEvent{
		Name: "omnimail:companion:frame",
		Data: map[string]any{"revision": c.revision, "view": c.frame},
	})
}

func (s *DesktopService) startCompanion(sess *profilemgr.Session) {
	c := &s.companion
	bounds := s.initialCompanionBounds()
	win := createCompanion(s.app, companionOptions(bounds))
	c.window, c.owner = win, sess.Ctx
	c.unwatch = context.AfterFunc(sess.Ctx, func() {
		if s.isQuitting() {
			return
		}
		application.InvokeAsync(func() {
			if c.window == win {
				c.dispose()
			}
		})
	})
	win.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		application.InvokeAsync(func() {
			if c.window != win {
				return
			}
			s.sendCompanionAction("close", "")
			c.clear()
		})
	})
	// WebView 未能加载或上报尺寸时，允许本轮退回工作台内的协作窗。
	c.startup = time.AfterFunc(8*time.Second, func() {
		if s.isQuitting() {
			return
		}
		application.InvokeAsync(func() {
			if c.window == win && !c.visible {
				s.sendCompanionAction("fallback", "")
				c.dispose()
			}
		})
	})
	s.trackCompanionPosition(win)
}

// SyncAgentCompanion 只接收主工作台生成的视图。序号覆盖重复挂载、迟到的流式更新和关闭事件。
func (s *DesktopService) SyncAgentCompanion(ctx context.Context, revision int64, frame *CompanionFrame) bool {
	c := &s.companion
	if s.win == nil || ctx.Value(application.WindowKey) != s.win || s.isQuitting() || revision <= 0 {
		return false
	}
	var sess *profilemgr.Session
	if frame != nil {
		if !frame.valid() || c.profiles == nil {
			return false
		}
		sess, _, _ = c.profiles.InspectActiveState()
		if sess == nil || sess.Meta.ID != frame.ProfileID {
			return false
		}
	}
	return application.InvokeSyncWithResult(func() bool {
		if revision <= c.revision || s.isQuitting() {
			return true
		}
		c.revision = revision
		if frame == nil || sess.Ctx.Err() != nil {
			c.dispose()
			return true
		}
		if c.owner != sess.Ctx {
			c.dispose()
			s.startCompanion(sess)
		}
		c.frame = frame
		c.publish()
		return true
	})
}

func (c *agentCompanion) current(ctx context.Context) bool {
	return c.window != nil && ctx.Value(application.WindowKey) == c.window && c.owner.Err() == nil && c.frame != nil
}

// ReadyAgentCompanion 在子窗口监听就绪后补发最新一帧，避免首条事件早于页面加载。
func (s *DesktopService) ReadyAgentCompanion(ctx context.Context) {
	application.InvokeSync(func() {
		c := &s.companion
		if c.current(ctx) {
			c.ready = true
			c.publish()
		}
	})
}

func (s *DesktopService) sendCompanionAction(action, callID string) {
	f := s.companion.frame
	if f == nil {
		return
	}
	s.win.DispatchWailsEvent(&application.CustomEvent{
		Name: "omnimail:companion:action",
		Data: map[string]string{"profileId": f.ProfileID, "sessionId": f.SessionID, "turnId": f.TurnID, "action": action, "callId": callID},
	})
}

func (s *DesktopService) ActOnAgentCompanion(ctx context.Context, turnID, action, callID string) {
	application.InvokeSync(func() {
		c := &s.companion
		if !c.current(ctx) || turnID != c.frame.TurnID || !c.frame.accepts(action, callID) {
			return
		}
		switch action {
		case "drag":
			c.window.HandleMessage("wails:drag")
			return
		case "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight":
			moveCompanion(c.window, action)
			return
		case "chat", "locate":
			wakeMainWindow(s.win)
		}
		s.sendCompanionAction(action, callID)
		if action == "close" {
			c.dispose()
		}
	})
}
