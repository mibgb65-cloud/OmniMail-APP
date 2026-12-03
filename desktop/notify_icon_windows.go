//go:build windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows/registry"
)

const windowsToastIconBGColor = "00000000"

var (
	winToastIconMu        sync.Mutex
	winToastCachedIconURI string
)

func windowsToastIconDir() string {
	if cacheDir, err := os.UserCacheDir(); err == nil && strings.TrimSpace(cacheDir) != "" {
		return filepath.Join(cacheDir, "OmniMail")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		return filepath.Join(cfgDir, "OmniMail")
	}
	return filepath.Join(os.TempDir(), "OmniMail")
}

// ensureWindowsToastIconFile 将对应浅/深色主题的内嵌品牌 PNG 落盘到持久化目录，
// 避免放在 Temp 目录被清理导致 Windows 通知中心图标丢失；文件内容一致时跳过写盘。
func ensureWindowsToastIconFile(dir string, dark bool) (string, error) {
	iconBytes := appIconForTheme(dark)
	if len(iconBytes) == 0 {
		return "", nil
	}
	name := "toast-icon-light.png"
	if dark {
		name = "toast-icon-dark.png"
	}
	target := filepath.Join(dir, name)
	if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, iconBytes) {
		return target, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, iconBytes, 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return target, nil
}

func currentWindowsToastIconPath() string {
	return syncWindowsToastThemeIcon(w32.IsSystemCurrentlyDarkMode())
}

// syncWindowsToastThemeIcon 按系统深/浅色外观落盘品牌图标并同步更新 AUMID IconUri。
func syncWindowsToastThemeIcon(dark bool) string {
	path, err := ensureWindowsToastIconFile(windowsToastIconDir(), dark)
	if err != nil || path == "" {
		return ""
	}
	winToastIconMu.Lock()
	changed := winToastCachedIconURI != path
	winToastCachedIconURI = path
	winToastIconMu.Unlock()
	if changed {
		_ = writeWindowsToastIconRegistry(path)
	}
	return path
}

func writeWindowsToastIconRegistry(iconPath string) error {
	if strings.TrimSpace(iconPath) == "" {
		return nil
	}
	app, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		`Software\Classes\AppUserModelId\`+windowsToastAppID,
		registry.SET_VALUE,
	)
	if err != nil {
		return err
	}
	defer app.Close()
	if err := app.SetStringValue("IconUri", iconPath); err != nil {
		return err
	}
	return app.SetStringValue("IconBackgroundColor", windowsToastIconBGColor)
}
