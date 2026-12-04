//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func transferForegroundPermission([]string) bool            { return false }
func allowCrossIntegritySingleInstanceMessages()            {}
func registerDesktopActivation()                            {}
func startDesktopToastActivator(func(string)) func()        { return func() {} }
func nativeWindowMinimised(*application.WebviewWindow) bool { return false }
func raiseNativeWindow(*application.WebviewWindow)          {}
