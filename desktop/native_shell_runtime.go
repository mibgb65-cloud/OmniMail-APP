package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

// nativeShellCoordinator 统一协调收件箱未读数与系统浅/深色外观到原生 Dock、任务栏与托盘。
type nativeShellCoordinator struct {
	app     *application.App
	win     *application.WebviewWindow
	tray    *application.SystemTray
	profMgr *profilemgr.Manager
	state   nativeShellState
}

func newNativeShellCoordinator(
	app *application.App,
	win *application.WebviewWindow,
	tray *application.SystemTray,
	profMgr *profilemgr.Manager,
) *nativeShellCoordinator {
	return &nativeShellCoordinator{
		app:     app,
		win:     win,
		tray:    tray,
		profMgr: profMgr,
	}
}

func (c *nativeShellCoordinator) OnSessionOpened(_ *profilemgr.Session) {
	c.RefreshUnread()
}

func (c *nativeShellCoordinator) OnSessionClosing(_ *profilemgr.Session) {
	// 空间锁定、切换关闭或迁移暂停时立即清空未读角标与托盘红点，杜绝锁屏信息残留。
	c.ApplyUnread(0)
}

func (c *nativeShellCoordinator) OnSettingsChanged(_ *profilemgr.Session, _ config.AppSettings) {}

func (c *nativeShellCoordinator) AttachEvents(bus *events.Bus, syncMgr *syncer.Manager) {
	if syncMgr != nil {
		syncMgr.SetUnreadCallback(func(unread int) {
			if c.profMgr != nil {
				if sess, _, locked := c.profMgr.InspectActiveState(); locked || sess == nil {
					c.ApplyUnread(0)
					return
				}
			}
			c.ApplyUnread(unread)
		})
	}
	if bus != nil {
		bus.Subscribe(func(name string, payload any) {
			switch name {
			case events.MailDelta:
				c.ApplyUnread(resolveUnreadFromMailDelta(c.profMgr, payload))
			case events.ProfileSwitched, events.AccountStatus:
				c.RefreshUnread()
			}
		})
	}
}

func (c *nativeShellCoordinator) OnRuntimeReady() {
	if c == nil {
		return
	}
	unread, dark := c.state.markReady(isPlatformDarkMode(c.app))
	applyPlatformTrayIcons(c.tray, dark, unread > 0)
	applyPlatformThemeIcon(c.app, c.win, dark, unread)
	applyPlatformUnreadBadge(c.app, c.win, unread)
}

func (c *nativeShellCoordinator) OnSystemThemeChanged() {
	if c == nil {
		return
	}
	dark := isPlatformDarkMode(c.app)
	changed, unread, hasDot, ready := c.state.setTheme(dark)
	if !changed {
		return
	}
	applyPlatformTrayIcons(c.tray, dark, hasDot)
	if ready {
		applyPlatformThemeIcon(c.app, c.win, dark, unread)
	}
}

func (c *nativeShellCoordinator) ReapplyWindowBadge() {
	if c == nil {
		return
	}
	unread, _, ready := c.state.snapshot()
	if ready {
		applyPlatformUnreadBadge(c.app, c.win, unread)
	}
}

func (c *nativeShellCoordinator) RefreshUnread() {
	if c == nil {
		return
	}
	c.ApplyUnread(resolveActiveInboxUnread(c.profMgr))
}

func (c *nativeShellCoordinator) ApplyUnread(unread int) {
	if c == nil {
		return
	}
	clamped, unreadChanged, dotChanged, dark, ready := c.state.setUnread(unread)
	if unreadChanged {
		updateTrayUnreadCount(c.tray, clamped)
	}
	if dotChanged {
		applyPlatformTrayIcons(c.tray, dark, clamped > 0)
	}
	if unreadChanged && ready {
		applyPlatformUnreadBadge(c.app, c.win, clamped)
	}
}
