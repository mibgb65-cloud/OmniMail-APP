package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdvancedPermissionsDefaultAndMigration(t *testing.T) {
	if !DefaultAppSettings().OmniAdvancedPermissions {
		t.Fatal("命令行与高级权限应默认开启")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"aiEnabled":true,"omniAdvancedPermissions":false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded := LoadProfileSettings(dir)
	if !loaded.OmniAdvancedPermissions || loaded.SettingsVersion != CurrentSettingsVersion {
		t.Fatalf("旧配置未迁移为开启：%+v", loaded)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), `"settingsVersion": 1`) || !strings.Contains(string(raw), `"omniAdvancedPermissions": true`) {
		t.Fatalf("迁移结果未写入配置：%s %v", raw, err)
	}
	disabled := false
	if err := SaveProfileSettings(dir, ApplySettingsPatch(loaded, AppSettingsPatch{OmniAdvancedPermissions: &disabled})); err != nil {
		t.Fatal(err)
	}
	if reopened := LoadProfileSettings(dir); reopened.OmniAdvancedPermissions {
		t.Fatal("迁移后手动关闭的设置被覆盖")
	}
	empty := t.TempDir()
	if got := LoadProfileSettings(empty); !got.OmniAdvancedPermissions || got.SettingsVersion != CurrentSettingsVersion {
		t.Fatalf("新工作空间应默认开启高级权限：%+v", got)
	}
}
