//go:build windows

package main

import (
	"math"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

const (
	cfHDROP         = uint16(15)
	dvAspectContent = uint32(1)
	tymedHGlobal    = uint32(1)

	dropEffectNone = uint32(0)
	dropEffectCopy = uint32(1)
	dropEffectLink = uint32(4)

	mkShift = uint32(0x0004)
)

var (
	dropOle32            = windows.NewLazySystemDLL("ole32.dll")
	dropShell32          = windows.NewLazySystemDLL("shell32.dll")
	dropUser32           = windows.NewLazySystemDLL("user32.dll")
	procOleInit          = dropOle32.NewProc("OleInitialize")
	procRegDragDrop      = dropOle32.NewProc("RegisterDragDrop")
	procRevokeDrag       = dropOle32.NewProc("RevokeDragDrop")
	procReleaseStgMedium = dropOle32.NewProc("ReleaseStgMedium")
	procDragQueryFileW   = dropShell32.NewProc("DragQueryFileW")
	procGetDpiForWindow  = dropUser32.NewProc("GetDpiForWindow")
)

type oleFormatEtc struct {
	CfFormat uint16
	Ptd      uintptr
	DwAspect uint32
	Lindex   int32
	Tymed    uint32
}

type oleStgMedium struct {
	Tymed          uint32
	HGlobal        uintptr
	PUnkForRelease uintptr
}

type comDataObjectVtbl struct {
	comUnknownVtbl
	getData, getDataHere, queryGetData uintptr
}

type comDataObject struct {
	vtbl *comDataObjectVtbl
}

func hdropFormatEtc() oleFormatEtc {
	return oleFormatEtc{
		CfFormat: cfHDROP,
		Ptd:      0,
		DwAspect: dvAspectContent,
		Lindex:   -1,
		Tymed:    tymedHGlobal,
	}
}

func queryDataObjectHasHDROP(obj *comDataObject) bool {
	if obj == nil || obj.vtbl == nil || obj.vtbl.queryGetData == 0 {
		return false
	}
	fmtEtc := hdropFormatEtc()
	hr, _, _ := syscall.SyscallN(
		obj.vtbl.queryGetData,
		uintptr(unsafe.Pointer(obj)),
		uintptr(unsafe.Pointer(&fmtEtc)),
	)
	return int32(hr) == 0
}

func extractHDROPFiles(obj *comDataObject) []string {
	if obj == nil || obj.vtbl == nil || obj.vtbl.getData == 0 {
		return nil
	}
	fmtEtc := hdropFormatEtc()
	var medium oleStgMedium
	hr, _, _ := syscall.SyscallN(
		obj.vtbl.getData,
		uintptr(unsafe.Pointer(obj)),
		uintptr(unsafe.Pointer(&fmtEtc)),
		uintptr(unsafe.Pointer(&medium)),
	)
	if int32(hr) < 0 || medium.HGlobal == 0 {
		return nil
	}
	defer procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&medium)))

	return queryFilenamesFromHDROP(medium.HGlobal)
}

func queryFilenamesFromHDROP(hDrop uintptr) []string {
	if hDrop == 0 {
		return nil
	}
	cnt, _, _ := procDragQueryFileW.Call(hDrop, 0xFFFFFFFF, 0, 0)
	count := uint32(cnt)
	if count == 0 || count > 4096 {
		return nil
	}
	out := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		n, _, _ := procDragQueryFileW.Call(hDrop, uintptr(i), 0, 0)
		charLen := uint32(n)
		if charLen == 0 {
			continue
		}
		buf := make([]uint16, charLen+1)
		written, _, _ := procDragQueryFileW.Call(
			hDrop,
			uintptr(i),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(charLen+1),
		)
		if uint32(written) > 0 {
			out = append(out, windows.UTF16ToString(buf))
		}
	}
	return out
}

func unpackPointL(packed uintptr) (int32, int32) {
	x := int32(uint32(packed))
	y := int32(uint32(packed >> 32))
	return x, y
}

func physicalClientToCSSPoint(clientX, clientY int, dpi uint32) (int, int) {
	if dpi == 0 || dpi == 96 {
		return clientX, clientY
	}
	scale := 96.0 / float64(dpi)
	return int(math.Round(float64(clientX) * scale)), int(math.Round(float64(clientY) * scale))
}

func getWindowDPIForDrop(hwnd w32.HWND) uint32 {
	if hwnd != 0 && procGetDpiForWindow.Find() == nil {
		dpi, _, _ := procGetDpiForWindow.Call(uintptr(hwnd))
		if dpi > 0 {
			return uint32(dpi)
		}
	}
	return 96
}

func screenPointToWebviewCSS(hwnd w32.HWND, screenX, screenY int32) (int, int) {
	if hwnd == 0 {
		return int(screenX), int(screenY)
	}
	cx, cy, ok := w32.ScreenToClient(hwnd, int(screenX), int(screenY))
	if !ok {
		return int(screenX), int(screenY)
	}
	return physicalClientToCSSPoint(cx, cy, getWindowDPIForDrop(hwnd))
}

func chooseCopyDropEffect(allowed uint32) uint32 {
	if allowed&dropEffectCopy != 0 {
		return dropEffectCopy
	}
	if allowed&dropEffectLink != 0 {
		return dropEffectLink
	}
	return dropEffectNone
}
