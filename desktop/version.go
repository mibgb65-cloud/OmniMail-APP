package main

import (
	"os"
	"runtime"
	"strings"

	"omnimail/internal/updater"
)

// 以下构建元数据由打包脚本通过 -ldflags "-X main.AppVersion=... -X main.ReleaseChannel=... -X main.BuildTime=... -X main.ReleaseRepo=..." 单一来源注入。
var (
	AppVersion     = "v0.0.1"
	ReleaseChannel = "stable"
	BuildTime      = "dev"
	ReleaseRepo    = "mibgb65-cloud/OmniMail-APP"
)

type AppBuildInfo struct {
	Version      string `json:"version"`
	Channel      string `json:"channel"` // "alpha" | "beta" | "stable"
	BuildTime    string `json:"buildTime"`
	Platform     string `json:"platform"`    // runtime.GOOS: "windows" | "darwin" | "linux"
	Arch         string `json:"arch"`        // runtime.GOARCH: "amd64" | "arm64"
	PackageType  string `json:"packageType"` // Linux: "deb" | "archlinux" | "appimage"; macOS: "dmg"; Windows: "exe"
	IsAlpha      bool   `json:"isAlpha"`
	IsBeta       bool   `json:"isBeta"`       // 严格仅当 ch == "beta" 时为 true
	IsPrerelease bool   `json:"isPrerelease"` // ch == "alpha" || ch == "beta"
}

func normalizedAppVersion() string {
	return updater.NormalizeVersion(AppVersion)
}

func normalizedReleaseChannel() string {
	return updater.NormalizeChannel(ReleaseChannel, AppVersion)
}

func normalizedReleaseRepo() string {
	if envRepo := strings.TrimSpace(os.Getenv("OMNIMAIL_RELEASE_REPO")); envRepo != "" {
		return strings.Trim(envRepo, "/")
	}
	repo := strings.Trim(strings.TrimSpace(ReleaseRepo), "/")
	if repo == "" {
		return "mibgb65-cloud/OmniMail-APP"
	}
	return repo
}

// GetAppBuildInfo 返回当前二进制注入的版本号、发布通道与构建时间，供顶栏与「设置 → 关于」展示。
func (s *DesktopService) GetAppBuildInfo() AppBuildInfo {
	ver := normalizedAppVersion()
	ch := normalizedReleaseChannel()
	bt := strings.TrimSpace(BuildTime)
	if bt == "" {
		bt = "dev"
	}
	pkgType := "exe"
	switch runtime.GOOS {
	case "darwin":
		pkgType = "dmg"
	case "linux":
		pkgType = updater.DetectRuntimeLinuxPackageFormat()
	}
	return AppBuildInfo{
		Version:      ver,
		Channel:      ch,
		BuildTime:    bt,
		Platform:     runtime.GOOS,
		Arch:         runtime.GOARCH,
		PackageType:  pkgType,
		IsAlpha:      ch == "alpha",
		IsBeta:       ch == "beta",
		IsPrerelease: ch == "alpha" || ch == "beta",
	}
}

func isNewerReleaseVersion(current, candidate string) bool {
	return updater.IsNewerVersion(current, candidate)
}
