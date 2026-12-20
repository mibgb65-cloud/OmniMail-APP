//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// 创建无边框窗口时，Wails 在首次 Show 之前就会调整边框并激活窗口。
// 仅在本应用 UI 线程的创建和显示调用内，阻止带标记的辅助窗接管焦点。
func keepCompanionPassive(code int, target w32.WPARAM, info w32.LPARAM) w32.LRESULT {
	const activate, setFocus = 5, 9 // HCBT_ACTIVATE, HCBT_SETFOCUS
	const marker = w32.WS_EX_NOACTIVATE | w32.WS_EX_TOOLWINDOW | w32.WS_EX_TOPMOST
	if code == activate || code == setFocus {
		style := w32.GetWindowLong(w32.HWND(target), w32.GWL_EXSTYLE)
		if style&marker == marker {
			return 1
		}
	}
	return w32.CallNextHookEx(0, code, target, info)
}

func companionFocusGuard() w32.HHOOK {
	thread := w32.DWORD(w32.GetCurrentThreadId())
	return w32.SetWindowsHookEx(w32.WH_CBT, keepCompanionPassive, 0, thread)
}

func createCompanion(app *application.App, opts application.WebviewWindowOptions) *application.WebviewWindow {
	// ExStyle 会整体覆盖框架默认值，保留透明合成、子控件、置顶与任务栏隐藏样式。
	opts.Windows.ExStyle = w32.WS_EX_NOREDIRECTIONBITMAP | w32.WS_EX_CONTROLPARENT |
		w32.WS_EX_TOPMOST | w32.WS_EX_TOOLWINDOW | w32.WS_EX_NOACTIVATE
	guard := companionFocusGuard()
	defer w32.UnhookWindowsHookEx(guard)
	return app.Window.NewWithOptions(opts)
}

func showAgentCompanion(w *application.WebviewWindow) {
	guard := companionFocusGuard()
	defer w32.UnhookWindowsHookEx(guard)
	w.Show()
	// 用户主动点击后仍可用键盘操作小窗。
	hwnd := resolveWindowHWND(w)
	style := w32.GetWindowLong(hwnd, w32.GWL_EXSTYLE)
	w32.SetWindowLong(hwnd, w32.GWL_EXSTYLE, uint32(style)&^w32.WS_EX_NOACTIVATE)
}
