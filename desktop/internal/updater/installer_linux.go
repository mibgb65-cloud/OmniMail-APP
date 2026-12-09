//go:build linux

package updater

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func DetectLocalInstall(exePath string) LocalInstallInfo {
	osReleaseRaw, _ := os.ReadFile("/etc/os-release")
	return classifyLinuxInstallEnv(
		exePath,
		os.Getenv("APPIMAGE"),
		string(osReleaseRaw),
		probePacmanOwnsFile,
		probeDpkgOwnsFile,
	)
}

func LaunchInstaller(cleanPkgPath string, _ LocalInstallInfo, _ bool) error {
	clean := filepath.Clean(strings.TrimSpace(cleanPkgPath))
	pkgFmt, _, ok := HasValidLinuxInstallerExt(filepath.Base(clean))
	if !ok {
		return errors.New("Linux 更新安装包必须为 .deb、.pkg.tar.zst 或 .AppImage 格式")
	}

	if pkgFmt == LinuxFormatAppImage {
		_ = os.Chmod(clean, 0o755)
		return RevealInstallerInExplorer(clean)
	}
	if pkgFmt == LinuxFormatArch {
		if pamac, err := exec.LookPath("pamac-installer"); err == nil {
			if startErr := exec.Command(pamac, clean).Start(); startErr == nil {
				return nil
			}
		}
		return RevealInstallerInExplorer(clean)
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
		return errors.New("未检测到 xdg-open，请前往更新缓存目录手动完成升级")
	}
	return exec.Command(xdgOpen, dir).Start()
}
