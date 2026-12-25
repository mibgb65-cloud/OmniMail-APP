package updater

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"omnimail/internal/apperr"
)

// UpdatesTempDir 返回受控的更新安装包临时目录 <os.TempDir()>/OmniMail-Updates。
func UpdatesTempDir() string {
	return filepath.Join(os.TempDir(), "OmniMail-Updates")
}

// ValidateTrustedDownloadURL 严格限制仅允许受信任 HTTPS 域名或 OMNIMAIL_RELEASE_FEED_URL 同源地址。
func ValidateTrustedDownloadURL(rawURL string, feedOverride string) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > 2048 {
		return apperr.New(apperr.CodeInvalidInput, "更新下载链接无效")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return apperr.New(apperr.CodeInvalidInput, "更新下载链接格式无效")
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())

	if ov := strings.TrimSpace(feedOverride); ov != "" {
		if ovu, err := url.Parse(ov); err == nil && ovu.Host != "" {
			sameOrigin := strings.EqualFold(u.Scheme, ovu.Scheme) && strings.EqualFold(u.Host, ovu.Host)
			if sameOrigin && (scheme == "https" || isLoopbackHost(host)) {
				return nil
			}
		}
	}

	if scheme != "https" {
		return apperr.New(apperr.CodeInvalidInput, "仅允许通过 HTTPS 下载更新包")
	}
	if isTrustedGitHubHost(host) {
		return nil
	}
	return apperr.New(apperr.CodeInvalidInput, fmt.Sprintf("已拦截不受信任的更新下载域名：%s", host))
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isTrustedGitHubHost(host string) bool {
	if host == "github.com" ||
		host == "api.github.com" ||
		host == "objects.githubusercontent.com" ||
		host == "release-assets.githubusercontent.com" {
		return true
	}
	return strings.HasSuffix(host, ".githubusercontent.com")
}

func expectedInstallerExt(goos string) string {
	switch resolveTargetOS(goos) {
	case "darwin":
		return ".dmg"
	case "linux":
		return LinuxPackageExt(DetectRuntimeLinuxPackageFormat())
	default:
		return ".exe"
	}
}

func isAllowedInstallerFileForOS(fileName string, goos string) (string, bool) {
	switch resolveTargetOS(goos) {
	case "darwin":
		return ".dmg", strings.EqualFold(filepath.Ext(fileName), ".dmg") && len(fileName) > len(".dmg")
	case "linux":
		_, _, ok := HasValidLinuxInstallerExt(fileName)
		return ".deb / .pkg.tar.zst / .AppImage", ok
	default:
		return ".exe", strings.EqualFold(filepath.Ext(fileName), ".exe") && len(fileName) > len(".exe")
	}
}

// SanitizeAssetFileName 校验并返回当前运行平台合法的安装包文件名（禁止路径穿越）。
func SanitizeAssetFileName(name string) (string, error) {
	return SanitizeAssetFileNameForOS(name, runtime.GOOS)
}

// SanitizeAssetFileNameForOS 按指定平台校验安装包后缀（windows -> .exe，darwin -> .dmg，linux -> .deb/.pkg.tar.zst/.AppImage）。
func SanitizeAssetFileNameForOS(name string, goos string) (string, error) {
	trimmed := strings.TrimSpace(name)
	base := filepath.Base(trimmed)
	if base == "" || base == "." || base == ".." || base != trimmed {
		return "", apperr.New(apperr.CodeInvalidInput, "更新安装包文件名无效")
	}
	if strings.ContainsAny(base, `/\:*?"<>|`) {
		return "", apperr.New(apperr.CodeInvalidInput, "更新安装包文件名包含非法字符")
	}
	wantDesc, ok := isAllowedInstallerFileForOS(base, goos)
	if !ok {
		return "", apperr.New(apperr.CodeInvalidInput, fmt.Sprintf("更新安装包必须为 %s 格式", wantDesc))
	}
	return base, nil
}

// ValidateInstallerInTempDir 校验目标路径严格位于 UpdatesTempDir() 直接子级且符合当前平台安装包后缀。
func ValidateInstallerInTempDir(filePath string) (string, error) {
	return ValidateInstallerInTempDirForOS(filePath, runtime.GOOS)
}

// ValidateInstallerInTempDirForOS 按指定平台校验受控临时目录内的更新安装包路径与扩展名。
func ValidateInstallerInTempDirForOS(filePath string, goos string) (string, error) {
	trimmed := strings.TrimSpace(filePath)
	if trimmed == "" {
		return "", apperr.New(apperr.CodeInvalidInput, "更新安装包路径为空")
	}
	cleanPath := filepath.Clean(trimmed)
	cleanBase := filepath.Clean(UpdatesTempDir())
	if !strings.EqualFold(filepath.Dir(cleanPath), cleanBase) {
		return "", apperr.New(apperr.CodeInvalidInput, "已阻止运行更新文件夹以外的安装程序")
	}
	wantDesc, ok := isAllowedInstallerFileForOS(filepath.Base(cleanPath), goos)
	if !ok {
		return "", apperr.New(apperr.CodeInvalidInput, fmt.Sprintf("目标更新文件不是有效的 %s 安装包", wantDesc))
	}
	st, err := os.Stat(cleanPath)
	if err != nil || st.IsDir() || st.Size() <= 0 {
		return "", apperr.New(apperr.CodeInvalidInput, "更新安装包文件不存在或已被系统清理")
	}
	return cleanPath, nil
}
