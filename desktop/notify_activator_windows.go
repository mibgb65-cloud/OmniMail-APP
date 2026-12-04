//go:build windows

package main

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	windowsToastActivatorCLSID = "{7E5A9B4C-2D18-4F6E-9A31-5C8B7D4E2F10}"
	toastCOMActivatorFlag      = "--toast-com-activator"

	comSOK               = uintptr(0)
	comENoInterface      = uintptr(0x80004002)
	comEPointer          = uintptr(0x80004003)
	comClassENoAgg       = uintptr(0x80040110)
	comClsCtxLocalServer = uintptr(0x4)
	comRegClsMultipleUse = uintptr(0x1)
	comInitMultithreaded = uintptr(0x0)
)

var (
	toastOle32         = windows.NewLazySystemDLL("ole32.dll")
	toastCoInitEx      = toastOle32.NewProc("CoInitializeEx")
	toastCoUninit      = toastOle32.NewProc("CoUninitialize")
	toastCoRegisterCls = toastOle32.NewProc("CoRegisterClassObject")
	toastCoRevokeCls   = toastOle32.NewProc("CoRevokeClassObject")

	clsidToastActivator               = toastGUID(windowsToastActivatorCLSID)
	iidIUnknown                       = toastGUID("{00000000-0000-0000-C000-000000000046}")
	iidIClassFactory                  = toastGUID("{00000001-0000-0000-C000-000000000046}")
	iidNotificationActivationCallback = toastGUID("{53E31837-6600-4A81-9395-75CFFE746F94}")
)

type comUnknownVtbl struct{ queryInterface, addRef, release uintptr }
type comClassFactoryVtbl struct {
	comUnknownVtbl
	createInstance, lockServer uintptr
}
type comClassFactory struct{ vtbl *comClassFactoryVtbl }
type comToastActivatorVtbl struct {
	comUnknownVtbl
	activate uintptr
}
type comToastActivator struct{ vtbl *comToastActivatorVtbl }

var (
	toastActivatorMu      sync.RWMutex
	toastActivatorHandler func(invokedArgs string)
	toastActivatorPinner  runtime.Pinner

	toastClassFactoryObj = &comClassFactory{
		vtbl: &comClassFactoryVtbl{
			comUnknownVtbl: comUnknownVtbl{
				queryInterface: syscall.NewCallback(toastFactoryQueryInterface),
				addRef:         syscall.NewCallback(toastCOMAddRefRelease),
				release:        syscall.NewCallback(toastCOMAddRefRelease),
			},
			createInstance: syscall.NewCallback(toastFactoryCreateInstance),
			lockServer:     syscall.NewCallback(toastFactoryLockServer),
		},
	}

	toastActivatorObj = &comToastActivator{
		vtbl: &comToastActivatorVtbl{
			comUnknownVtbl: comUnknownVtbl{
				queryInterface: syscall.NewCallback(toastActivatorQueryInterface),
				addRef:         syscall.NewCallback(toastCOMAddRefRelease),
				release:        syscall.NewCallback(toastCOMAddRefRelease),
			},
			activate: syscall.NewCallback(toastActivatorActivate),
		},
	}
)

func init() {
	toastActivatorPinner.Pin(toastClassFactoryObj)
	toastActivatorPinner.Pin(toastClassFactoryObj.vtbl)
	toastActivatorPinner.Pin(toastActivatorObj)
	toastActivatorPinner.Pin(toastActivatorObj.vtbl)
}

func guidEqual(a, b *windows.GUID) bool               { return a != nil && b != nil && *a == *b }
func toastCOMAddRefRelease(uintptr) uintptr           { return 1 }
func toastFactoryLockServer(uintptr, uintptr) uintptr { return comSOK }

func toastFactoryQueryInterface(this uintptr, riid *windows.GUID, ppv *uintptr) uintptr {
	if ppv == nil {
		return comEPointer
	}
	if guidEqual(riid, &iidIClassFactory) || guidEqual(riid, &iidIUnknown) {
		*ppv = this
		return comSOK
	}
	*ppv = 0
	return comENoInterface
}

func toastFactoryCreateInstance(_ uintptr, punkOuter uintptr, riid *windows.GUID, ppv *uintptr) uintptr {
	if ppv == nil {
		return comEPointer
	}
	*ppv = 0
	if punkOuter != 0 {
		return comClassENoAgg
	}
	if guidEqual(riid, &iidNotificationActivationCallback) || guidEqual(riid, &iidIUnknown) {
		*ppv = uintptr(unsafe.Pointer(toastActivatorObj))
		return comSOK
	}
	return comENoInterface
}

func toastActivatorQueryInterface(this uintptr, riid *windows.GUID, ppv *uintptr) uintptr {
	if ppv == nil {
		return comEPointer
	}
	if guidEqual(riid, &iidNotificationActivationCallback) || guidEqual(riid, &iidIUnknown) {
		*ppv = this
		return comSOK
	}
	*ppv = 0
	return comENoInterface
}

func toastActivatorActivate(_ uintptr, _ *uint16, invokedArgs *uint16, _ uintptr, _ uint32) uintptr {
	raw := ""
	if invokedArgs != nil {
		raw = windows.UTF16PtrToString(invokedArgs)
	}
	toastActivatorMu.RLock()
	handler := toastActivatorHandler
	toastActivatorMu.RUnlock()
	if handler != nil {
		go handler(raw)
	}
	return comSOK
}

// startDesktopToastActivator 在独立 MTA 线程注册 Win32 Toast COM 激活服务器，使点击通知时可直接进程内唤醒并跳转。
func startDesktopToastActivator(onActivate func(invokedArgs string)) func() {
	toastActivatorMu.Lock()
	toastActivatorHandler = onActivate
	toastActivatorMu.Unlock()

	stopCh, ready, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hr, _, _ := toastCoInitEx.Call(0, comInitMultithreaded)
		inited := int32(hr) >= 0
		if inited {
			defer toastCoUninit.Call()
		}
		var cookie uint32
		registered := false
		if inited || uint32(hr) == 0x80010106 {
			r, _, _ := toastCoRegisterCls.Call(
				uintptr(unsafe.Pointer(&clsidToastActivator)),
				uintptr(unsafe.Pointer(toastClassFactoryObj)),
				comClsCtxLocalServer, comRegClsMultipleUse, uintptr(unsafe.Pointer(&cookie)),
			)
			registered = int32(r) >= 0
		}
		close(ready)
		<-stopCh
		if registered && cookie != 0 {
			toastCoRevokeCls.Call(uintptr(cookie))
		}
	}()
	<-ready
	var once sync.Once
	return func() {
		once.Do(func() {
			toastActivatorMu.Lock()
			toastActivatorHandler = nil
			toastActivatorMu.Unlock()
			close(stopCh)
			<-done
		})
	}
}
