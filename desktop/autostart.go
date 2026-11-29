package main

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const windowsRunKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const windowsRunValueName = "OmniMail"

// parseAutostartCommand 解析系统自启命令行字符串，识别是否启用开机自启及静默驻留托盘模式。
func parseAutostartCommand(raw string) (enabled bool, silentToTray bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false, false
	}
	lower := strings.ToLower(trimmed)
	silent := strings.Contains(lower, "--silent-tray") ||
		strings.Contains(lower, "--silent") ||
		strings.Contains(lower, "--minimized")
	return true, silent
}

func syncSystemAutostartWithMode(app *application.App, enabled bool, silentToTray bool) {
	if app == nil || app.Autostart == nil {
		return
	}
	if enabled {
		args := []string{"--autostart"}
		if silentToTray {
			args = append(args, "--silent-tray")
		}
		_ = app.Autostart.EnableWithOptions(application.AutostartOptions{
			Identifier: windowsRunValueName,
			Arguments:  args,
		})
		return
	}
	_ = app.Autostart.Disable()
}
