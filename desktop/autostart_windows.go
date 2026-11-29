//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows/registry"
)

func detectSystemAutostartState(app *application.App) (enabled bool, silentToTray bool, known bool) {
	key, err := registry.OpenKey(registry.CURRENT_USER, windowsRunKeyPath, registry.QUERY_VALUE)
	if err == nil {
		raw, _, valErr := key.GetStringValue(windowsRunValueName)
		_ = key.Close()
		if valErr == nil {
			en, silent := parseAutostartCommand(raw)
			if en {
				return true, silent, true
			}
		}
	}
	if app != nil && app.Autostart != nil {
		if en, autoErr := app.Autostart.IsEnabled(); autoErr == nil {
			return en, false, true
		}
	}
	return false, false, false
}
