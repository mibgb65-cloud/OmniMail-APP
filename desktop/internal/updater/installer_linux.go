//go:build linux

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
	if strings.HasPrefix(normalized, "/usr/") || strings.HasPrefix(normalized, "/opt/") {
		return LocalInstallInfo{
			IsInstalled: true,
			InstallDir:  filepath.Dir(cleanExe),
			InstallMode: "DebPackage",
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

func LaunchInstaller(cleanDebPath string, _ LocalInstallInfo, _ bool) error {
	clean := filepath.Clean(strings.TrimSpace(cleanDebPath))
	if !strings.EqualFold(filepath.Ext(clean), ".deb") {
		return errors.New("Linux 更新安装包必须为 .deb 软件包")
	}
	if xdgOpen, err := exec.LookPath("xdg-open"); err == nil {
		if startErr := exec.Command(xdgOpen, clean).Start(); startErr == nil {
			return nil
		}
	}
	return RevealInstallerInExplorer(clean)
}

func RevealInstallerInExplorer(filePath string) error {
	dir := UpdatesTempDir()
	if strings.TrimSpace(filePath) != "" {
		dir = filepath.Dir(filepath.Clean(filePath))
	}
	xdgOpen, err := exec.LookPath("xdg-open")
	if err != nil {
		return errors.New("未检测到 xdg-open，请前往临时目录手动安装 .deb 更新包")
	}
	return exec.Command(xdgOpen, dir).Start()
}
