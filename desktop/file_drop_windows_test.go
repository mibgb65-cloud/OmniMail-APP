//go:build windows

package main

import (
	"encoding/binary"
	"runtime"
	"syscall"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

func packPointL(x, y int32) uintptr {
	return uintptr(uint32(x)) | (uintptr(uint32(y)) << 32)
}

func buildTestHDROPGlobal(t *testing.T, paths []string) uintptr {
	t.Helper()
	// DROPFILES (20 bytes): pFiles(uint32=20), pt.x(int32), pt.y(int32), fNC(int32), fWide(int32=1)
	var utf16Units []uint16
	for _, p := range paths {
		utf16Units = append(utf16Units, utf16.Encode([]rune(p))...)
		utf16Units = append(utf16Units, 0)
	}
	utf16Units = append(utf16Units, 0)

	totalBytes := 20 + len(utf16Units)*2
	src := make([]byte, totalBytes)
	binary.LittleEndian.PutUint32(src[0:4], 20)
	binary.LittleEndian.PutUint32(src[16:20], 1) // fWide = TRUE
	for i, u := range utf16Units {
		binary.LittleEndian.PutUint16(src[20+i*2:20+i*2+2], u)
	}

	k32 := windows.NewLazySystemDLL("kernel32.dll")
	gAlloc := k32.NewProc("GlobalAlloc")
	gLock := k32.NewProc("GlobalLock")
	gUnlock := k32.NewProc("GlobalUnlock")
	moveMem := k32.NewProc("RtlMoveMemory")

	const gmemMoveableZero = 0x0042
	hMem, _, err := gAlloc.Call(gmemMoveableZero, uintptr(totalBytes))
	if hMem == 0 {
		t.Fatalf("GlobalAlloc failed: %v", err)
	}
	ptr, _, _ := gLock.Call(hMem)
	if ptr == 0 {
		t.Fatalf("GlobalLock failed")
	}
	_, _, _ = moveMem.Call(ptr, uintptr(unsafe.Pointer(&src[0])), uintptr(totalBytes))
	_, _, _ = gUnlock.Call(hMem)
	return hMem
}

func TestWindowsDropCoordinateMathAndEffect(t *testing.T) {
	gx, gy := unpackPointL(packPointL(-640, 385))
	if gx != -640 || gy != 385 {
		t.Fatalf("unpackPointL negative multi-monitor coords mismatch: (%d, %d)", gx, gy)
	}
	cx, cy := physicalClientToCSSPoint(1080, 675, 144) // 150% DPI
	if cx != 720 || cy != 450 {
		t.Fatalf("150%% DPI physicalClientToCSSPoint expected (720, 450), got (%d, %d)", cx, cy)
	}
	if eff := chooseCopyDropEffect(dropEffectCopy | dropEffectLink); eff != dropEffectCopy {
		t.Fatalf("expected DROPEFFECT_COPY, got %d", eff)
	}
	if eff := chooseCopyDropEffect(dropEffectNone); eff != dropEffectNone {
		t.Fatalf("expected DROPEFFECT_NONE, got %d", eff)
	}
}

func TestWindowsCOMDropTargetRegistersAndExtractsUnicodeHDROP(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("omnimail-drop-test")
	u32 := windows.NewLazySystemDLL("user32.dll")
	createWin := u32.NewProc("CreateWindowExW")
	destroyWin := u32.NewProc("DestroyWindow")

	rawHWND, _, cErr := createWin.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(title)),
		0,
		0, 0, 400, 300,
		0, 0, 0, 0,
	)
	if rawHWND == 0 {
		t.Fatalf("CreateWindowExW failed: %v", cErr)
	}
	hwnd := w32.HWND(rawHWND)
	defer func() {
		revokeHWNDFileDropTarget(hwnd)
		_, _, _ = destroyWin.Call(rawHWND)
	}()

	var enteredShift, droppedShift bool
	var droppedFiles []string
	if err := registerHWNDFileDropTarget(hwnd, windowsDropCallbacks{
		onEnter: func(_, _ int, shift bool) { enteredShift = shift },
		onDrop: func(files []string, _, _ int, shift bool) {
			droppedFiles = append([]string(nil), files...)
			droppedShift = shift
		},
	}); err != nil {
		t.Fatalf("registerHWNDFileDropTarget failed: %v", err)
	}

	wantFiles := []string{
		`C:\Temp\20261209_测试录屏.mp4`,
		`C:\Temp\OmniMail-评审议程.pdf`,
	}
	hGlobal := buildTestHDROPGlobal(t, wantFiles)
	dataObj := &comDataObject{
		vtbl: &comDataObjectVtbl{
			comUnknownVtbl: comUnknownVtbl{
				addRef:  syscall.NewCallback(toastCOMAddRefRelease),
				release: syscall.NewCallback(toastCOMAddRefRelease),
			},
			queryGetData: syscall.NewCallback(func(_ uintptr, f *oleFormatEtc) uintptr {
				if f != nil && f.CfFormat == cfHDROP && f.DwAspect == dvAspectContent && f.Lindex == -1 && (f.Tymed&tymedHGlobal) != 0 {
					return comSOK
				}
				return uintptr(0x80040064) // DV_E_FORMATETC
			}),
			getData: syscall.NewCallback(func(_ uintptr, f *oleFormatEtc, m *oleStgMedium) uintptr {
				if f == nil || m == nil || f.CfFormat != cfHDROP {
					return uintptr(0x80040064)
				}
				m.Tymed = tymedHGlobal
				m.HGlobal = hGlobal
				m.PUnkForRelease = 0
				return comSOK
			}),
		},
	}
	var pinner runtime.Pinner
	pinner.Pin(dataObj)
	pinner.Pin(dataObj.vtbl)
	defer pinner.Unpin()

	thisPtr := uintptr(unsafe.Pointer(winDropTargetObj))
	dataPtr := uintptr(unsafe.Pointer(dataObj))
	effect := dropEffectCopy | dropEffectLink
	pt := packPointL(180, 120)

	hr, _, _ := syscall.SyscallN(winDropTargetObj.vtbl.dragEnter, thisPtr, dataPtr, uintptr(mkShift), pt, uintptr(unsafe.Pointer(&effect)))
	if hr != comSOK || effect != dropEffectCopy || !enteredShift {
		t.Fatalf("DragEnter failed: hr=%x effect=%d shift=%v", hr, effect, enteredShift)
	}

	effect = dropEffectCopy
	hr, _, _ = syscall.SyscallN(winDropTargetObj.vtbl.drop, thisPtr, dataPtr, uintptr(mkShift), pt, uintptr(unsafe.Pointer(&effect)))
	if hr != comSOK || effect != dropEffectCopy || !droppedShift {
		t.Fatalf("Drop failed: hr=%x effect=%d shift=%v", hr, effect, droppedShift)
	}
	if len(droppedFiles) != 2 || droppedFiles[0] != wantFiles[0] || droppedFiles[1] != wantFiles[1] {
		t.Fatalf("extracted HDROP paths mismatch: got=%v want=%v", droppedFiles, wantFiles)
	}
}
