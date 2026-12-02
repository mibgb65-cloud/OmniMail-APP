//go:build !windows

package main

import (
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func detectSystemAutostartState(app *application.App) (enabled bool, silentToTray bool, known bool) {
	if app != nil && app.Autostart != nil {
		if st, err := app.Autostart.Status(); err == nil {
			if !st.Enabled {
				return false, false, true
			}
			if st.Path != "" {
				if raw, readErr := os.ReadFile(st.Path); readErr == nil {
					for _, line := range strings.Split(string(raw), "\n") {
						trimmed := strings.TrimSpace(line)
						if strings.HasPrefix(trimmed, "Exec=") {
							en, silent := parseAutostartCommand(strings.TrimPrefix(trimmed, "Exec="))
							return en, silent, true
						}
					}
				}
			}
			return true, false, true
		}
	}
	return false, false, false
}
