//go:build windows

package main

import (
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

type comDropTargetVtbl struct {
	comUnknownVtbl
	dragEnter, dragOver, dragLeave, drop uintptr
}

type comDropTarget struct {
	vtbl *comDropTargetVtbl
}

type windowsDropCallbacks struct {
	hwnd    w32.HWND
	onEnter func(cssX, cssY int, shift bool)
	onOver  func(cssX, cssY int, shift bool)
	onLeave func()
	onDrop  func(files []string, cssX, cssY int, shift bool)
}

var (
	iidIDropTarget = windows.GUID{
		Data1: 0x00000122,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}

	winDropPinner runtime.Pinner
	winDropMu     sync.Mutex
	winDropActive struct {
		registeredHWND w32.HWND
		cb             windowsDropCallbacks
		hasFiles       bool
		lastX, lastY   int
		lastShift      bool
		lastSentAt     time.Time
	}

	winDropTargetObj = &comDropTarget{
		vtbl: &comDropTargetVtbl{
			comUnknownVtbl: comUnknownVtbl{
				queryInterface: syscall.NewCallback(winDropQueryInterface),
				addRef:         syscall.NewCallback(toastCOMAddRefRelease),
				release:        syscall.NewCallback(toastCOMAddRefRelease),
			},
			dragEnter: syscall.NewCallback(winDropDragEnter),
			dragOver:  syscall.NewCallback(winDropDragOver),
			dragLeave: syscall.NewCallback(winDropDragLeave),
			drop:      syscall.NewCallback(winDropDrop),
		},
	}
)

func init() {
	winDropPinner.Pin(winDropTargetObj)
	winDropPinner.Pin(winDropTargetObj.vtbl)
}

func winDropQueryInterface(this uintptr, riid *windows.GUID, ppv *uintptr) uintptr {
	if ppv == nil {
		return comEPointer
	}
	if guidEqual(riid, &iidIDropTarget) || guidEqual(riid, &iidIUnknown) {
		*ppv = this
		return comSOK
	}
	*ppv = 0
	return comENoInterface
}

func winDropDragEnter(_ uintptr, dataObj *comDataObject, grfKeyState uintptr, ptPacked uintptr, pdwEffect *uint32) uintptr {
	if pdwEffect == nil {
		return comEPointer
	}
	hasHDROP := queryDataObjectHasHDROP(dataObj)
	sx, sy := unpackPointL(ptPacked)
	shift := (uint32(grfKeyState) & mkShift) != 0

	winDropMu.Lock()
	winDropActive.hasFiles = hasHDROP
	cb := winDropActive.cb
	var cssX, cssY int
	if hasHDROP {
		cssX, cssY = screenPointToWebviewCSS(cb.hwnd, sx, sy)
		winDropActive.lastX, winDropActive.lastY = cssX, cssY
		winDropActive.lastShift = shift
		winDropActive.lastSentAt = time.Now()
	}
	winDropMu.Unlock()

	if !hasHDROP {
		*pdwEffect = dropEffectNone
		return comSOK
	}
	*pdwEffect = chooseCopyDropEffect(*pdwEffect)
	if cb.onEnter != nil && *pdwEffect != dropEffectNone {
		cb.onEnter(cssX, cssY, shift)
	}
	return comSOK
}

func winDropDragOver(_ uintptr, grfKeyState uintptr, ptPacked uintptr, pdwEffect *uint32) uintptr {
	if pdwEffect == nil {
		return comEPointer
	}
	sx, sy := unpackPointL(ptPacked)
	shift := (uint32(grfKeyState) & mkShift) != 0

	winDropMu.Lock()
	hasFiles := winDropActive.hasFiles
	cb := winDropActive.cb
	var cssX, cssY int
	shouldNotify := false
	if hasFiles {
		cssX, cssY = screenPointToWebviewCSS(cb.hwnd, sx, sy)
		dx, dy := cssX-winDropActive.lastX, cssY-winDropActive.lastY
		now := time.Now()
		if shift != winDropActive.lastShift || dx*dx+dy*dy >= 16 || now.Sub(winDropActive.lastSentAt) >= 25*time.Millisecond {
			winDropActive.lastX, winDropActive.lastY = cssX, cssY
			winDropActive.lastShift = shift
			winDropActive.lastSentAt = now
			shouldNotify = true
		}
	}
	winDropMu.Unlock()

	if !hasFiles {
		*pdwEffect = dropEffectNone
		return comSOK
	}
	*pdwEffect = chooseCopyDropEffect(*pdwEffect)
	if shouldNotify && cb.onOver != nil && *pdwEffect != dropEffectNone {
		cb.onOver(cssX, cssY, shift)
	}
	return comSOK
}

func winDropDragLeave(_ uintptr) uintptr {
	winDropMu.Lock()
	winDropActive.hasFiles = false
	cb := winDropActive.cb
	winDropMu.Unlock()
	if cb.onLeave != nil {
		cb.onLeave()
	}
	return comSOK
}

func winDropDrop(_ uintptr, dataObj *comDataObject, grfKeyState uintptr, ptPacked uintptr, pdwEffect *uint32) uintptr {
	if pdwEffect == nil {
		return comEPointer
	}
	sx, sy := unpackPointL(ptPacked)
	shift := (uint32(grfKeyState) & mkShift) != 0

	winDropMu.Lock()
	wasFiles := winDropActive.hasFiles
	winDropActive.hasFiles = false
	cb := winDropActive.cb
	winDropMu.Unlock()

	files := extractHDROPFiles(dataObj)
	if !wasFiles || len(files) == 0 {
		*pdwEffect = dropEffectNone
		if cb.onLeave != nil {
			cb.onLeave()
		}
		return comSOK
	}
	*pdwEffect = chooseCopyDropEffect(*pdwEffect)
	if *pdwEffect == dropEffectNone {
		if cb.onLeave != nil {
			cb.onLeave()
		}
		return comSOK
	}
	cssX, cssY := screenPointToWebviewCSS(cb.hwnd, sx, sy)
	if cb.onDrop != nil {
		cb.onDrop(files, cssX, cssY, shift)
	}
	return comSOK
}
