//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func detectSystemAutostartState(app *application.App) (enabled bool, silentToTray bool, known bool) {
	if app != nil && app.Autostart != nil {
		if en, err := app.Autostart.IsEnabled(); err == nil {
			return en, false, true
		}
	}
	return false, false, false
}
