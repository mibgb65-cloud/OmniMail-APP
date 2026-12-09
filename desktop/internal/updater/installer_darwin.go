//go:build darwin

package updater

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

func DetectLocalInstall(exePath string) LocalInstallInfo {
	cleanExe := filepath.Clean(strings.TrimSpace(exePath))
	normalized := filepath.ToSlash(cleanExe)
	if idx := strings.Index(strings.ToLower(normalized), ".app/contents/macos/"); idx > 0 {
		bundleEnd := idx + len(".app")
		return LocalInstallInfo{
			IsInstalled: true,
			InstallDir:  filepath.Clean(normalized[:bundleEnd]),
			InstallMode: "AppBundle",
		}
	}
	exeDir := ""
	if cleanExe != "" && cleanExe != "." {
		exeDir = filepath.Dir(cleanExe)
	}
	return LocalInstallInfo{
		IsInstalled: false,
		InstallDir:  exeDir,
		InstallMode: "CurrentUser",
	}
}

func LaunchInstaller(cleanDmgPath string, _ LocalInstallInfo, _ bool) error {
	clean := filepath.Clean(strings.TrimSpace(cleanDmgPath))
	if !strings.EqualFold(filepath.Ext(clean), ".dmg") {
		return errors.New("macOS 更新安装包必须为 .dmg 磁盘映像")
	}
	return exec.Command("/usr/bin/open", clean).Start()
}

func RevealInstallerInExplorer(filePath string) error {
	trimmed := strings.TrimSpace(filePath)
	if trimmed != "" {
		clean := filepath.Clean(trimmed)
		return exec.Command("/usr/bin/open", "-R", clean).Start()
	}
	return exec.Command("/usr/bin/open", UpdatesTempDir()).Start()
}
