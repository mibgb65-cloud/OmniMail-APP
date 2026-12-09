//go:build linux

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func setupPlatformRuntime(app *application.App, svc *DesktopService, shell *nativeShellCoordinator) {
	if app != nil {
		for _, ev := range []events.ApplicationEventType{
			events.Linux.SystemThemeChanged,
			events.Common.ThemeChanged,
		} {
			app.Event.OnApplicationEvent(ev, func(_ *application.ApplicationEvent) {
				shell.OnSystemThemeChanged()
			})
		}
		app.Event.OnApplicationEvent(events.Linux.ApplicationStartup, func(_ *application.ApplicationEvent) {
			initLinuxNotificationCenter(app, svc)
			shell.OnRuntimeReady()
		})
	}
	if svc != nil && svc.mainWindow() != nil {
		svc.mainWindow().OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
			initLinuxNotificationCenter(app, svc)
			shell.OnRuntimeReady()
		})
	}
}

func isPlatformDarkMode(app *application.App) bool {
	if app != nil && app.Env != nil {
		return app.Env.IsDarkMode()
	}
	return detectSystemDarkTheme()
}

func applyPlatformThemeIcon(app *application.App, _ *application.WebviewWindow, dark bool, _ int) {
	_, _ = ensureLinuxToastIconFile(dark)
	if app != nil {
		if icon := appIconForTheme(dark); len(icon) > 0 {
			app.SetIcon(icon)
		}
	}
}

func applyPlatformTrayIcons(tray *application.SystemTray, dark bool, hasUnread bool) {
	if tray != nil {
		if icon := cachedTrayIconPNG(dark, hasUnread); len(icon) > 0 {
			tray.SetIcon(icon)
		}
	}
}

func applyPlatformUnreadBadge(_ *application.App, _ *application.WebviewWindow, _ int) {}
