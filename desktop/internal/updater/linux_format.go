package updater

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	LinuxFormatDeb      = "deb"
	LinuxFormatArch     = "archlinux"
	LinuxFormatAppImage = "appimage"

	InstallModeDeb      = "DebPackage"
	InstallModeArch     = "ArchPackage"
	InstallModeAppImage = "AppImage"
)

// NormalizeLinuxPackageFormat 归一化 Linux 包格式名称；空值或未知值默认返回空字符串由调用方决定回退。
func NormalizeLinuxPackageFormat(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "deb", ".deb", "debian", "ubuntu", strings.ToLower(InstallModeDeb):
		return LinuxFormatDeb
	case "arch", "archlinux", "pacman", ".pkg.tar.zst", strings.ToLower(InstallModeArch):
		return LinuxFormatArch
	case "appimage", ".appimage", strings.ToLower(InstallModeAppImage):
		return LinuxFormatAppImage
	default:
		return ""
	}
}

// LinuxPackageExt 返回给定 Linux 包格式对应的标准文件后缀。
func LinuxPackageExt(format string) string {
	switch NormalizeLinuxPackageFormat(format) {
	case LinuxFormatDeb:
		return ".deb"
	case LinuxFormatArch:
		return ".pkg.tar.zst"
	default:
		return ".AppImage"
	}
}

// HasValidLinuxInstallerExt 判断文件名是否具备受支持的 Linux 安装包扩展名，并返回归一化格式与标准后缀。
func HasValidLinuxInstallerExt(fileName string) (string, string, bool) {
	low := strings.ToLower(strings.TrimSpace(fileName))
	switch {
	case strings.HasSuffix(low, ".pkg.tar.zst") && len(low) > len(".pkg.tar.zst"):
		return LinuxFormatArch, ".pkg.tar.zst", true
	case strings.HasSuffix(low, ".deb") && len(low) > len(".deb"):
		return LinuxFormatDeb, ".deb", true
	case strings.HasSuffix(low, ".appimage") && len(low) > len(".appimage"):
		return LinuxFormatAppImage, ".AppImage", true
	default:
		return "", "", false
	}
}

// DetectRuntimeLinuxPackageFormat 在 Linux 运行时自动推断最匹配的更新包格式；非 Linux 平台回退返回 appimage。
func DetectRuntimeLinuxPackageFormat() string {
	if ov := NormalizeLinuxPackageFormat(os.Getenv("OMNIMAIL_LINUX_PKG_FORMAT")); ov != "" {
		return ov
	}
	if runtime.GOOS != "linux" {
		return LinuxFormatAppImage
	}
	exePath, _ := os.Executable()
	osReleaseRaw, _ := os.ReadFile("/etc/os-release")
	info := classifyLinuxInstallEnv(
		exePath,
		os.Getenv("APPIMAGE"),
		string(osReleaseRaw),
		probePacmanOwnsFile,
		probeDpkgOwnsFile,
	)
	if fmtName := NormalizeLinuxPackageFormat(info.InstallMode); fmtName != "" {
		return fmtName
	}
	return LinuxFormatAppImage
}

func classifyLinuxInstallEnv(
	exePath string,
	appImageEnv string,
	osRelease string,
	pacmanOwns func(string) bool,
	dpkgOwns func(string) bool,
) LocalInstallInfo {
	if appImg := strings.TrimSpace(appImageEnv); appImg != "" {
		cleanImg := filepath.Clean(appImg)
		return LocalInstallInfo{
			IsInstalled: true,
			InstallDir:  filepath.Dir(cleanImg),
			InstallMode: InstallModeAppImage,
		}
	}

	cleanExe := filepath.Clean(strings.TrimSpace(exePath))
	normalized := filepath.ToSlash(cleanExe)
	isSystemPath := strings.HasPrefix(normalized, "/usr/") || strings.HasPrefix(normalized, "/opt/")
	exeDir := ""
	if cleanExe != "" && cleanExe != "." {
		exeDir = filepath.Dir(cleanExe)
	}
	if !isSystemPath {
		return LocalInstallInfo{
			IsInstalled: false,
			InstallDir:  exeDir,
			InstallMode: "CurrentUser",
		}
	}

	if pacmanOwns != nil && pacmanOwns(cleanExe) {
		return LocalInstallInfo{IsInstalled: true, InstallDir: exeDir, InstallMode: InstallModeArch}
	}
	if dpkgOwns != nil && dpkgOwns(cleanExe) {
		return LocalInstallInfo{IsInstalled: true, InstallDir: exeDir, InstallMode: InstallModeDeb}
	}

	switch parseDistroFamily(osRelease) {
	case LinuxFormatArch:
		return LocalInstallInfo{IsInstalled: true, InstallDir: exeDir, InstallMode: InstallModeArch}
	case LinuxFormatDeb:
		return LocalInstallInfo{IsInstalled: true, InstallDir: exeDir, InstallMode: InstallModeDeb}
	default:
		return LocalInstallInfo{IsInstalled: false, InstallDir: exeDir, InstallMode: "CurrentUser"}
	}
}

func parseDistroFamily(osRelease string) string {
	var tokens []string
	for _, rawLine := range strings.Split(osRelease, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "ID=") || strings.HasPrefix(line, "ID_LIKE=") {
			val := strings.Trim(strings.SplitN(line, "=", 2)[1], `"'`)
			tokens = append(tokens, strings.Fields(strings.ToLower(val))...)
		}
	}
	for _, tok := range tokens {
		switch tok {
		case "arch", "archlinux", "manjaro", "endeavouros", "cachyos", "garuda", "artix":
			return LinuxFormatArch
		case "debian", "ubuntu", "linuxmint", "pop", "deepin", "uos", "kali", "raspbian", "zorin", "elementary":
			return LinuxFormatDeb
		}
	}
	return ""
}

func probePacmanOwnsFile(filePath string) bool {
	pacmanBin, err := exec.LookPath("pacman")
	if err != nil || filePath == "" {
		return false
	}
	return exec.Command(pacmanBin, "-Qoq", filePath).Run() == nil
}

func probeDpkgOwnsFile(filePath string) bool {
	dpkgBin, err := exec.LookPath("dpkg-query")
	if err != nil || filePath == "" {
		return false
	}
	return exec.Command(dpkgBin, "-S", filePath).Run() == nil
}
