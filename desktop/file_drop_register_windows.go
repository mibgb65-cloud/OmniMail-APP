//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func registerHWNDFileDropTarget(hwnd w32.HWND, cb windowsDropCallbacks) error {
	if hwnd == 0 {
		return nil
	}
	cb.hwnd = hwnd
	winDropMu.Lock()
	already := winDropActive.registeredHWND == hwnd
	winDropActive.cb = cb
	winDropMu.Unlock()
	if already {
		return nil
	}
	_, _, _ = procOleInit.Call(0)
	hr, _, _ := procRegDragDrop.Call(uintptr(hwnd), uintptr(unsafe.Pointer(winDropTargetObj)))
	// 0x80040101 = DRAGDROP_E_ALREADYREGISTERED
	if int32(hr) < 0 && uint32(hr) != 0x80040101 {
		return syscall.Errno(hr)
	}
	winDropMu.Lock()
	winDropActive.registeredHWND = hwnd
	winDropMu.Unlock()
	return nil
}

func revokeHWNDFileDropTarget(hwnd w32.HWND) {
	if hwnd == 0 {
		return
	}
	winDropMu.Lock()
	if winDropActive.registeredHWND == hwnd {
		winDropActive.registeredHWND = 0
		winDropActive.cb = windowsDropCallbacks{}
		winDropActive.hasFiles = false
	}
	winDropMu.Unlock()
	_, _, _ = procRevokeDrag.Call(uintptr(hwnd))
}

func installWindowsFileDropTarget(win *application.WebviewWindow) {
	if win == nil {
		return
	}
	application.InvokeAsync(func() {
		hwnd := resolveWindowHWND(win)
		if hwnd == 0 {
			return
		}
		_ = registerHWNDFileDropTarget(hwnd, windowsDropCallbacks{
			onEnter: func(cssX, cssY int, shift bool) {
				win.ExecJS(fmt.Sprintf(
					"window._wails?.handleDragEnter?.();window._wails?.handleDragOver?.(%d,%d);window.__omnimailSyncNativeDrag?.(%d,%d,%t,true);",
					cssX, cssY, cssX, cssY, shift,
				))
			},
			onOver: func(cssX, cssY int, shift bool) {
				win.ExecJS(fmt.Sprintf(
					"window._wails?.handleDragOver?.(%d,%d);window.__omnimailSyncNativeDrag?.(%d,%d,%t,true);",
					cssX, cssY, cssX, cssY, shift,
				))
			},
			onLeave: func() {
				win.ExecJS("window._wails?.handleDragLeave?.();window.__omnimailSyncNativeDrag?.(0,0,false,false);")
			},
			onDrop: func(files []string, cssX, cssY int, shift bool) {
				recordNativeFileDropShift(shift)
				win.ExecJS("window.__omnimailSyncNativeDrag?.(0,0,false,false);")
				win.InitiateFrontendDropProcessing(files, cssX, cssY)
			},
		})
	})
}
