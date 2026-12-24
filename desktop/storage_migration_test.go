//go:build !bindings

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitialSetupInstallerPaths(t *testing.T) {
	root := t.TempDir()
	local := filepath.Join(root, "Local")
	custom := filepath.Join(root, "测试 文件夹", "Mail")
	for _, tc := range []struct {
		name, install, selected, want string
	}{
		{"default", filepath.Join(local, "Programs", "OmniMail"), "", filepath.Join(local, "OmniMail", "Data")},
		{"empty legacy path", filepath.Join(local, "OmniMail"), "", filepath.Join(local, "OmniMailData")},
		{"custom", filepath.Join(local, "OmniMail"), custom, custom},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &DesktopStateStore{configRoot: t.TempDir(), localRoot: local, installDir: tc.install}
			if err := os.MkdirAll(filepath.Dir(store.bootstrapFilePath()), 0o700); err != nil {
				t.Fatal(err)
			}
			raw := []byte(`{"dataDir":"` + filepath.ToSlash(tc.selected) + `","initialized":false}`)
			if err := os.WriteFile(store.bootstrapFilePath(), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			info := store.getBootstrapStorageInfo()
			if info.DataDir != tc.want || info.Initialized {
				t.Fatalf("首次启动目录错误：%+v", info)
			}
			if _, _, err := store.commitInitialSetup(info.DataDir, DesktopPreferences{}); err != nil {
				t.Fatal(err)
			}
			if boot := store.readBootstrap(); !boot.Initialized || boot.DataDir != tc.want {
				t.Fatalf("首次配置未持久化：%+v", boot)
			}
		})
	}
}

func TestStorageInspectAndMigration(t *testing.T) {
	root := t.TempDir()
	installDir := filepath.Join(root, "AppInstall")
	_ = os.MkdirAll(installDir, 0o700)

	store := &DesktopStateStore{
		configRoot: filepath.Join(root, "roaming"),
		localRoot:  filepath.Join(root, "local"),
		installDir: installDir,
	}
	svc := NewDesktopService(store, LaunchIntent{})

	oldDir := store.getDataDir()
	_ = ensureDataLayout(oldDir)
	sampleMail := filepath.Join(oldDir, "cache", "mail", "msg-001.eml")
	if err := os.WriteFile(sampleMail, []byte("Subject: Migration Test\r\n\r\nHello"), 0o600); err != nil {
		t.Fatal(err)
	}

	if check := svc.InspectTargetDirectory(filepath.Join(installDir, "data")); check.Valid {
		t.Fatal("位于程序安装目录内的路径必须被拒绝")
	}
	if check := svc.InspectTargetDirectory(filepath.Join(oldDir, "nested")); check.Valid {
		t.Fatal("当前数据目录的子目录必须被拒绝")
	}

	targetA := filepath.Join(root, "VolumeD", "MailStoreA")
	resA, err := svc.MigrateDataDirectory(targetA, true)
	if err != nil {
		t.Fatalf("保留原副本迁移失败：%v", err)
	}
	if resA.NewDataDir != targetA || store.getDataDir() != targetA {
		t.Fatalf("迁移后 getDataDir() 未切换至新路径：%s", store.getDataDir())
	}
	if _, err := os.Stat(filepath.Join(targetA, "cache", "mail", "msg-001.eml")); err != nil {
		t.Fatalf("新目录缺少迁移后的邮件缓存文件：%v", err)
	}
	if _, err := os.Stat(sampleMail); err != nil {
		t.Fatal("keepSource=true 时原目录副本不应被删除")
	}

	targetB := filepath.Join(root, "VolumeE", "MailStoreB")
	if _, err := svc.MigrateDataDirectory(targetB, false); err != nil {
		t.Fatalf("清理原副本迁移失败：%v", err)
	}
	if _, err := os.Stat(targetA); !os.IsNotExist(err) {
		t.Fatal("keepSource=false 时原目录应在切换成功后清理")
	}

	// 冷启动 GetBootstrapState 跳过全目录递归体积扫描，显式 GetStorageInfo 才统计精确 UsedBytes。
	bootState := svc.GetBootstrapState()
	if bootState.Storage.UsedBytes != 0 || bootState.Storage.DataDir != targetB {
		t.Fatalf("GetBootstrapState 不应同步遍历目录体积：%+v", bootState.Storage)
	}
	fullInfo := svc.GetStorageInfo()
	if fullInfo.UsedBytes == 0 {
		t.Fatalf("显式调用 GetStorageInfo 应返回真实非零目录体积：%+v", fullInfo)
	}
}
