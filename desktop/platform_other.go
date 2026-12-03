//go:build !darwin && !windows && !linux

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func setupPlatformRuntime(app *application.App, svc *DesktopService, shell *nativeShellCoordinator) {
	if app != nil {
		app.Event.OnApplicationEvent(events.Common.ThemeChanged, func(_ *application.ApplicationEvent) {
			shell.OnSystemThemeChanged()
		})
	}
	if svc != nil && svc.mainWindow() != nil {
		svc.mainWindow().OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
			shell.OnRuntimeReady()
		})
	}
}

func isPlatformDarkMode(app *application.App) bool {
	return app != nil && app.Env != nil && app.Env.IsDarkMode()
}

func applyPlatformThemeIcon(app *application.App, _ *application.WebviewWindow, dark bool, _ int) {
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
