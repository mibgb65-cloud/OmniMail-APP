//go:build darwin

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
)

var macDockService = dock.New()

func setupPlatformRuntime(app *application.App, svc *DesktopService, shell *nativeShellCoordinator) {
	if app == nil {
		return
	}
	menu := application.NewMenuFromItems(
		application.NewAppMenu(),
		application.NewEditMenu(),
		application.NewWindowMenu(),
	)
	app.Menu.SetApplicationMenu(menu)

	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(_ *application.ApplicationEvent) {
		app.Show()
		if svc != nil {
			wakeMainWindow(svc.mainWindow())
		}
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationLaunchedWithUrl, func(event *application.ApplicationEvent) {
		if event == nil || event.Context() == nil || svc == nil {
			return
		}
		svc.handleExternalOpenArg(app, event.Context().URL())
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationOpenedWithFile, func(event *application.ApplicationEvent) {
		if event == nil || event.Context() == nil || svc == nil {
			return
		}
		if file := event.Context().Filename(); file != "" {
			svc.handleExternalOpenArg(app, file)
		}
		for _, file := range event.Context().OpenedFiles() {
			svc.handleExternalOpenArg(app, file)
		}
	})
	app.Event.OnApplicationEvent(events.Mac.ApplicationWillTerminate, func(_ *application.ApplicationEvent) {
		if svc != nil {
			svc.requestQuit()
		}
	})
	app.Event.OnApplicationEvent(events.Mac.ApplicationDidFinishLaunching, func(_ *application.ApplicationEvent) {
		initDarwinNotificationCenter(app, svc)
		shell.OnRuntimeReady()
	})
	for _, ev := range []events.ApplicationEventType{
		events.Mac.ApplicationDidChangeTheme,
		events.Mac.ApplicationDidChangeEffectiveAppearance,
		events.Common.ThemeChanged,
	} {
		app.Event.OnApplicationEvent(ev, func(_ *application.ApplicationEvent) {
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

func applyPlatformThemeIcon(app *application.App, _ *application.WebviewWindow, dark bool, unread int) {
	if app == nil {
		return
	}
	if icon := appIconForTheme(dark); len(icon) > 0 {
		app.SetIcon(icon)
	}
	// 更新 NSApplication 图标后重新断言 Dock 角标，确保切换深浅色时角标不丢失。
	applyPlatformUnreadBadge(app, nil, unread)
}

func applyPlatformTrayIcons(tray *application.SystemTray, dark bool, hasUnread bool) {
	if tray == nil {
		return
	}
	// Wails v3 macOS 托盘仅维护单一当前图标（SetDarkModeIcon 会直接覆盖 SetIcon），因此按当前外观单向同步。
	if icon := cachedTrayIconPNG(dark, hasUnread); len(icon) > 0 {
		tray.SetIcon(icon)
	}
}

func applyPlatformUnreadBadge(_ *application.App, _ *application.WebviewWindow, unread int) {
	label := formatMacDockBadge(unread)
	if label == "" {
		_ = macDockService.RemoveBadge()
		return
	}
	_ = macDockService.SetBadge(label)
}
