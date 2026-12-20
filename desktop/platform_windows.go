//go:build windows

package main

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

var winShellHandles struct {
	mu          sync.Mutex
	bigIcon     w32.HICON
	smallIcon   w32.HICON
	overlayIcon w32.HICON
}

func setupPlatformRuntime(app *application.App, svc *DesktopService, shell *nativeShellCoordinator) {
	if app != nil {
		for _, ev := range []events.ApplicationEventType{
			events.Windows.SystemThemeChanged,
			events.Common.ThemeChanged,
		} {
			app.Event.OnApplicationEvent(ev, func(_ *application.ApplicationEvent) {
				shell.OnSystemThemeChanged()
			})
		}
	}
	if svc == nil || svc.mainWindow() == nil {
		return
	}
	win := svc.mainWindow()
	installWindowsFileDropTarget(win)
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
		installWindowsFileDropTarget(win)
		shell.OnRuntimeReady()
	})
	for _, ev := range []events.WindowEventType{
		events.Common.WindowShow,
		events.Common.WindowRestore,
		events.Common.WindowUnMinimise,
		events.Windows.WindowRestore,
		events.Windows.WindowUnMinimise,
	} {
		win.OnWindowEvent(ev, func(_ *application.WindowEvent) {
			shell.ReapplyWindowBadge()
			// 从托盘隐藏恢复时 Explorer 重建任务栏按钮存在轻微异步延迟，补充一次短延迟重放确保角标稳固挂载。
			go func() {
				time.Sleep(140 * time.Millisecond)
				shell.ReapplyWindowBadge()
			}()
		})
	}
}

func isPlatformDarkMode(_ *application.App) bool {
	return w32.IsSystemCurrentlyDarkMode()
}

func applyPlatformThemeIcon(_ *application.App, win *application.WebviewWindow, dark bool, unread int) {
	syncWindowsToastThemeIcon(dark)
	iconBytes := appIconForTheme(dark)
	if len(iconBytes) == 0 {
		return
	}
	application.InvokeAsync(func() {
		hwnd := resolveWindowHWND(win)
		if hwnd == 0 {
			return
		}
		w32.SetTheme(uintptr(hwnd), dark)
		newBig, bigErr := w32.CreateLargeHIconFromImage(iconBytes)
		newSmall, smallErr := w32.CreateSmallHIconFromImage(iconBytes)
		winShellHandles.mu.Lock()
		oldBig := winShellHandles.bigIcon
		oldSmall := winShellHandles.smallIcon
		if bigErr == nil && newBig != 0 {
			w32.SendMessage(hwnd, w32.WM_SETICON, w32.ICON_BIG, uintptr(newBig))
			winShellHandles.bigIcon = newBig
		} else {
			oldBig = 0
		}
		if smallErr == nil && newSmall != 0 {
			w32.SendMessage(hwnd, w32.WM_SETICON, w32.ICON_SMALL, uintptr(newSmall))
			winShellHandles.smallIcon = newSmall
		} else {
			oldSmall = 0
		}
		winShellHandles.mu.Unlock()

		if oldBig != 0 && oldBig != newBig {
			w32.DestroyIcon(oldBig)
		}
		if oldSmall != 0 && oldSmall != newSmall {
			w32.DestroyIcon(oldSmall)
		}
		applyWindowsOverlayOnMainThread(hwnd, unread)
	})
}

func applyPlatformTrayIcons(tray *application.SystemTray, _ bool, hasUnread bool) {
	if tray == nil {
		return
	}
	if light := cachedTrayIconPNG(false, hasUnread); len(light) > 0 {
		tray.SetIcon(light)
	}
	if dark := cachedTrayIconPNG(true, hasUnread); len(dark) > 0 {
		tray.SetDarkModeIcon(dark)
	}
}

func applyPlatformUnreadBadge(_ *application.App, win *application.WebviewWindow, unread int) {
	application.InvokeAsync(func() {
		hwnd := resolveWindowHWND(win)
		if hwnd == 0 {
			return
		}
		applyWindowsOverlayOnMainThread(hwnd, unread)
	})
}

func resolveWindowHWND(win *application.WebviewWindow) w32.HWND {
	if win == nil {
		return 0
	}
	ptr := win.NativeWindow()
	if ptr == nil {
		return 0
	}
	return w32.HWND(uintptr(ptr))
}

func applyWindowsOverlayOnMainThread(hwnd w32.HWND, unread int) {
	tb, err := w32.NewTaskbarList3()
	if err != nil || tb == nil {
		return
	}
	defer tb.Release()

	label := formatWindowsTaskbarBadge(unread)
	if label == "" {
		_ = tb.SetOverlayIcon(hwnd, 0, nil)
		winShellHandles.mu.Lock()
		old := winShellHandles.overlayIcon
		winShellHandles.overlayIcon = 0
		winShellHandles.mu.Unlock()
		if old != 0 {
			w32.DestroyIcon(old)
		}
		return
	}

	pngBytes, err := renderBadgeOverlayPNG(label)
	if err != nil {
		return
	}
	hicon, err := w32.CreateSmallHIconFromImage(pngBytes)
	if err != nil || hicon == 0 {
		return
	}
	desc := w32.MustStringToUTF16Ptr(formatWindowsOverlayDesc(unread))
	if err := tb.SetOverlayIcon(hwnd, hicon, desc); err != nil {
		w32.DestroyIcon(hicon)
		return
	}
	winShellHandles.mu.Lock()
	old := winShellHandles.overlayIcon
	winShellHandles.overlayIcon = hicon
	winShellHandles.mu.Unlock()
	if old != 0 && old != hicon {
		w32.DestroyIcon(old)
	}
}
