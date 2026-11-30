//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

var (
	wakeUser32            = windows.NewLazySystemDLL("user32.dll")
	wakeFindWindow        = wakeUser32.NewProc("FindWindowW")
	wakeFindMessageWindow = wakeUser32.NewProc("FindWindowExW")
	wakeGetWindowPID      = wakeUser32.NewProc("GetWindowThreadProcessId")
	wakeAllowForeground   = wakeUser32.NewProc("AllowSetForegroundWindow")
	wakeSendMessage       = wakeUser32.NewProc("SendMessageTimeoutW")
	wakeIsIconic          = wakeUser32.NewProc("IsIconic")
	wakeBringToTop        = wakeUser32.NewProc("BringWindowToTop")
	wakeSetForeground     = wakeUser32.NewProc("SetForegroundWindow")
	wakeGetForeground     = wakeUser32.NewProc("GetForegroundWindow")
	wakeGetWindowLong     = wakeUser32.NewProc("GetWindowLongW")
	wakeSetWindowPos      = wakeUser32.NewProc("SetWindowPos")
)

func transferForegroundPermission(args []string) bool {
	class, _ := windows.UTF16PtrFromString("wails-app-" + desktopInstanceID + "-sic")
	name, _ := windows.UTF16PtrFromString("wails-app-" + desktopInstanceID + "-siw")
	hwnd, _, _ := wakeFindWindow.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(name)))
	messageOnly := hwnd == 0
	if hwnd == 0 {
		// Wails 在 Windows 上创建 HWND_MESSAGE；FindWindowW 不一定能命中消息窗口。
		hwnd, _, _ = wakeFindMessageWindow.Call(^uintptr(2), 0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(name)))
	}
	if hwnd == 0 {
		return false
	}
	var pid uint32
	wakeGetWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || pid == uint32(os.Getpid()) {
		return false
	}
	wakeAllowForeground.Call(uintptr(pid))
	if !messageOnly {
		return false // Wails 自己能找到并转发普通窗口。
	}
	return forwardToMessageWindow(hwnd, args)
}

func forwardToMessageWindow(hwnd uintptr, args []string) bool {
	// FindWindowW 不枚举消息专用窗口。沿用 Wails v3 的 WM_COPYDATA 帧，只补它的查找缺口。
	exe, _ := os.Executable()
	dir, _ := os.Getwd()
	body, err := json.Marshal(application.SecondInstanceData{
		Args: args, WorkingDir: dir, AdditionalData: map[string]string{"executable": filepath.Base(exe)},
	})
	if err != nil || len(body) > 32<<10 {
		return false
	}
	text, err := windows.UTF16FromString(string(body))
	if err != nil {
		return false
	}
	packet := struct {
		tag  uintptr
		size uint32
		data *uint16
	}{1542, uint32(len(text) * 2), &text[0]}
	var result uintptr
	sent, _, _ := wakeSendMessage.Call(hwnd, 0x004A, 0, uintptr(unsafe.Pointer(&packet)), 0x0002, 1500, uintptr(unsafe.Pointer(&result)))
	return sent != 0
}

func nativeWindowMinimised(win *application.WebviewWindow) bool {
	if hwnd := uintptr(win.NativeWindow()); hwnd != 0 {
		result, _, _ := wakeIsIconic.Call(hwnd)
		return result != 0
	}
	return false
}

func raiseNativeWindow(win *application.WebviewWindow) {
	application.InvokeSync(func() {
		hwnd := uintptr(win.NativeWindow())
		if hwnd == 0 {
			return
		}
		wakeBringToTop.Call(hwnd)
		wakeSetForeground.Call(hwnd)
		foreground, _, _ := wakeGetForeground.Call()
		if foreground == hwnd {
			return
		}
		const exTopmost = 0x8
		const flags = 0x0001 | 0x0002 | 0x0040                    // SWP_NOSIZE | SWP_NOMOVE | SWP_SHOWWINDOW
		style, _, _ := wakeGetWindowLong.Call(hwnd, ^uintptr(19)) // GWL_EXSTYLE = -20
		if style&exTopmost == 0 {
			ok, _, _ := wakeSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, flags)
			if ok != 0 {
				wakeSetWindowPos.Call(hwnd, ^uintptr(1), 0, 0, 0, 0, flags)
			}
		}
		wakeSetForeground.Call(hwnd)
	})
}
