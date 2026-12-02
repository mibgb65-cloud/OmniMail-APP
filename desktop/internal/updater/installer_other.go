//go:build !windows && !darwin && !linux

package updater

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

func DetectLocalInstall(exePath string) LocalInstallInfo {
	cleanExe := filepath.Clean(strings.TrimSpace(exePath))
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

func LaunchInstaller(_ string, _ LocalInstallInfo, _ bool) error {
	return errors.New("当前平台暂不支持自动启动更新安装程序")
}

func RevealInstallerInExplorer(filePath string) error {
	dir := UpdatesTempDir()
	if strings.TrimSpace(filePath) != "" {
		dir = filepath.Dir(filepath.Clean(filePath))
	}
	return exec.Command("xdg-open", dir).Start()
}
