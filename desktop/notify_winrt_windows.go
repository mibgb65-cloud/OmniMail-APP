//go:build windows

package main

import (
	"context"
	"errors"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	toastCombase  = windows.NewLazySystemDLL("combase.dll")
	toastRoInit   = toastCombase.NewProc("RoInitialize")
	toastRoClose  = toastCombase.NewProc("RoUninitialize")
	toastCreateHS = toastCombase.NewProc("WindowsCreateString")
	toastDeleteHS = toastCombase.NewProc("WindowsDeleteString")
	toastFactory  = toastCombase.NewProc("RoGetActivationFactory")
	toastActivate = toastCombase.NewProc("RoActivateInstance")
)

var (
	iidToastManager = toastGUID("{50ac103f-d235-4598-bbef-98fe4d1a3ad4}")
	iidToastFactory = toastGUID("{04124b20-82c6-4229-b109-fd9ed4662b53}")
	iidToastXML     = toastGUID("{f7f3a506-1e87-42d6-bcfb-b8c809fa5494}")
	iidToastXMLIO   = toastGUID("{6cd0e74e-ee65-4489-9ebf-ca43e87ba637}")
	errToastWinRT   = errors.New("Windows 未接受这条通知，请检查「设置 → 系统 → 通知」后重试")
)

func toastGUID(s string) windows.GUID {
	guid, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return guid
}

type toastCOM struct{ vtable *[12]uintptr }

func (obj *toastCOM) release() {
	if obj != nil {
		syscall.SyscallN(obj.vtable[2], uintptr(unsafe.Pointer(obj)))
	}
}

func (obj *toastCOM) query(iid *windows.GUID) (*toastCOM, error) {
	var out *toastCOM
	hr, _, _ := syscall.SyscallN(obj.vtable[0], uintptr(unsafe.Pointer(obj)), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return toastCOMResult(hr, out)
}

func toastCOMResult(hr uintptr, obj *toastCOM) (*toastCOM, error) {
	if int32(hr) < 0 || obj == nil {
		return nil, errToastWinRT
	}
	return obj, nil
}

func newToastHString(s string) (uintptr, error) {
	text, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, errToastWinRT
	}
	var value uintptr
	hr, _, _ := toastCreateHS.Call(uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1), uintptr(unsafe.Pointer(&value)))
	if int32(hr) < 0 {
		return 0, errToastWinRT
	}
	return value, nil
}

func getToastFactory(class string, iid *windows.GUID) (*toastCOM, error) {
	name, err := newToastHString(class)
	if err != nil {
		return nil, err
	}
	defer toastDeleteHS.Call(name)
	var obj *toastCOM
	hr, _, _ := toastFactory.Call(name, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&obj)))
	return toastCOMResult(hr, obj)
}

func loadToastDocument(markup string) (*toastCOM, error) {
	class, err := newToastHString("Windows.Data.Xml.Dom.XmlDocument")
	if err != nil {
		return nil, err
	}
	defer toastDeleteHS.Call(class)
	var raw *toastCOM
	hr, _, _ := toastActivate.Call(class, uintptr(unsafe.Pointer(&raw)))
	if raw, err = toastCOMResult(hr, raw); err != nil {
		return nil, err
	}
	defer raw.release()
	xmlIO, err := raw.query(&iidToastXMLIO)
	if err != nil {
		return nil, err
	}
	defer xmlIO.release()
	xmlText, err := newToastHString(markup)
	if err != nil {
		return nil, err
	}
	defer toastDeleteHS.Call(xmlText)
	// IInspectable 占 6 个槽；IXmlDocumentIO::LoadXml 是首个接口方法。
	hr, _, _ = syscall.SyscallN(xmlIO.vtable[6], uintptr(unsafe.Pointer(xmlIO)), xmlText)
	if int32(hr) < 0 {
		return nil, errToastWinRT
	}
	return raw.query(&iidToastXML)
}

func submitWindowsToast(ctx context.Context, markup string) error {
	// WinRT 初始化与引用释放都留在同一个 OS 线程；不启动 PowerShell 或 CLR。
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := toastRoInit.Call(1) // RO_INIT_MULTITHREADED
	if int32(hr) >= 0 {
		defer toastRoClose.Call()
	} else if uint32(hr) != 0x80010106 { // 已由应用初始化为 STA
		return errToastWinRT
	}
	notifier, err := newWindowsToastNotifier()
	if err != nil {
		return err
	}
	defer notifier.release()
	var setting int32
	hr, _, _ = syscall.SyscallN(notifier.vtable[8], uintptr(unsafe.Pointer(notifier)), uintptr(unsafe.Pointer(&setting)))
	if int32(hr) >= 0 {
		if err := windowsToastSettingError(setting); err != nil {
			return err
		}
	}
	doc, err := loadToastDocument(markup)
	if err != nil {
		return err
	}
	defer doc.release()
	notification, err := createWindowsToast(doc)
	if err != nil {
		return err
	}
	defer notification.release()
	if err := ctx.Err(); err != nil {
		return err
	}
	hr, _, _ = syscall.SyscallN(notifier.vtable[6], uintptr(unsafe.Pointer(notifier)), uintptr(unsafe.Pointer(notification)))
	if int32(hr) < 0 {
		return errToastWinRT
	}
	return nil
}

func createWindowsToast(doc *toastCOM) (*toastCOM, error) {
	factory, err := getToastFactory("Windows.UI.Notifications.ToastNotification", &iidToastFactory)
	if err != nil {
		return nil, err
	}
	defer factory.release()
	var out *toastCOM
	hr, _, _ := syscall.SyscallN(factory.vtable[6], uintptr(unsafe.Pointer(factory)), uintptr(unsafe.Pointer(doc)), uintptr(unsafe.Pointer(&out)))
	return toastCOMResult(hr, out)
}

func newWindowsToastNotifier() (*toastCOM, error) {
	manager, err := getToastFactory("Windows.UI.Notifications.ToastNotificationManager", &iidToastManager)
	if err != nil {
		return nil, err
	}
	defer manager.release()
	app, err := newToastHString(windowsToastAppID)
	if err != nil {
		return nil, err
	}
	defer toastDeleteHS.Call(app)
	var notifier *toastCOM
	// CreateToastNotifierWithId 位于无参重载之后。
	hr, _, _ := syscall.SyscallN(manager.vtable[7], uintptr(unsafe.Pointer(manager)), app, uintptr(unsafe.Pointer(&notifier)))
	return toastCOMResult(hr, notifier)
}
