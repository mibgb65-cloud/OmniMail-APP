//go:build !bindings

package main

import (
	"path/filepath"
	"testing"
)

func TestInitialSetupPreservesInstallerPrefsAndAutostartCmdParser(t *testing.T) {
	if en, silent := parseAutostartCommand(`"C:\Program Files\OmniMail\OmniMail.exe" --autostart --silent-tray`); !en || !silent {
		t.Fatalf("含 --silent-tray 命令解析错误：en=%v silent=%v", en, silent)
	}
	if en, silent := parseAutostartCommand(`"C:\Program Files\OmniMail\OmniMail.exe" --autostart`); !en || silent {
		t.Fatalf("仅 --autostart 命令解析错误：en=%v silent=%v", en, silent)
	}
	if en, silent := parseAutostartCommand("   "); en || silent {
		t.Fatalf("空字符串不应解析为启用：en=%v silent=%v", en, silent)
	}

	root := t.TempDir()
	nsisDir := filepath.Join(root, "DDrive", "OmniMailData")
	store := &DesktopStateStore{
		configRoot: filepath.Join(root, "roaming"),
		localRoot:  filepath.Join(root, "local"),
		installDir: filepath.Join(root, "App"),
	}
	migrated := false
	store.SetMigrationHooks(func() { migrated = true }, func() error { migrated = true; return nil })

	if err := store.WriteBootstrapState(store.ReadBootstrapState()); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	_ = store.writeBootstrapUnlocked(BootstrapConfig{
		DataDir:     nsisDir,
		Initialized: false,
	})
	store.mu.Unlock()
	if _, err := store.savePreferences(DesktopPreferences{
		ThemePreference:   "system",
		ResolvedTheme:     "light",
		Language:          "zh-CN",
		CloseToTray:       true,
		LaunchAtStartup:   true,
		SilentStartToTray: true,
		AutoCheckUpdates:  true,
		UpdateChannel:     "beta",
	}); err != nil {
		t.Fatal(err)
	}

	for _, argDir := range []string{"", nsisDir} {
		boot, saved, err := store.commitInitialSetup(argDir, DesktopPreferences{
			ThemePreference: "dark",
			ResolvedTheme:   "dark",
			Language:        "en-US",
		})
		if err != nil {
			t.Fatalf("commitInitialSetup(%q) 失败：%v", argDir, err)
		}
		if migrated || !boot.Initialized || boot.DataDir != nsisDir {
			t.Fatalf("不应触发迁移且必须标记 initialized：migrated=%v boot=%+v", migrated, boot)
		}
		if !saved.CloseToTray || !saved.LaunchAtStartup || !saved.SilentStartToTray || saved.UpdateChannel != "beta" || saved.Language != "en-US" {
			t.Fatalf("首次引导保存外观后丢失了安装期已落盘偏好：%+v", saved)
		}
	}
}
