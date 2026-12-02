package updater

import (
	"fmt"
	"runtime"
	"strings"
)

func resolveTargetOS(targetOS string) string {
	trimmed := strings.ToLower(strings.TrimSpace(targetOS))
	if trimmed == "" {
		return runtime.GOOS
	}
	return trimmed
}

func resolveTargetArch(targetArch string) string {
	trimmed := strings.ToLower(strings.TrimSpace(targetArch))
	if trimmed == "" {
		trimmed = runtime.GOARCH
	}
	if trimmed == "arm64" || trimmed == "aarch64" {
		return "arm64"
	}
	return "amd64"
}

func matchPlatformAssets(goos string, goarch string, rawTag string, normVer string, assets []ghAsset) (string, string, int64, string) {
	switch resolveTargetOS(goos) {
	case "darwin":
		return matchDarwinAssets(rawTag, normVer, assets)
	case "linux":
		return matchLinuxAssets(resolveTargetArch(goarch), rawTag, normVer, assets)
	default:
		return matchWindowsAssets(rawTag, normVer, assets)
	}
}

func matchLinuxAssets(arch string, rawTag string, normVer string, assets []ghAsset) (string, string, int64, string) {
	var debAsset *ghAsset
	var sumsURL string
	canonical := InstallerAssetFileNameForTarget(rawTag, "linux", arch)
	altRaw := fmt.Sprintf("OmniMail-linux-%s-%s.deb", arch, strings.TrimSpace(rawTag))
	altNorm := fmt.Sprintf("OmniMail-linux-%s-%s.deb", arch, normVer)
	archToken := "linux-" + arch

	for i := range assets {
		a := &assets[i]
		name := strings.TrimSpace(a.Name)
		low := strings.ToLower(name)
		if low == "sha256sums.txt" || strings.HasSuffix(low, "sha256sums.txt") {
			sumsURL = strings.TrimSpace(a.BrowserDownloadURL)
			continue
		}
		if strings.EqualFold(name, canonical) || strings.EqualFold(name, altRaw) || strings.EqualFold(name, altNorm) {
			debAsset = a
			continue
		}
		if debAsset == nil && strings.HasSuffix(low, ".deb") && strings.Contains(low, archToken) {
			debAsset = a
		}
	}
	if debAsset == nil {
		return "", "", 0, sumsURL
	}
	return strings.TrimSpace(debAsset.Name), strings.TrimSpace(debAsset.BrowserDownloadURL), debAsset.Size, sumsURL
}

func matchDarwinAssets(rawTag string, normVer string, assets []ghAsset) (string, string, int64, string) {
	var dmgAsset *ghAsset
	var sumsURL string
	canonical := InstallerAssetFileNameForOS(rawTag, "darwin")
	altRaw := fmt.Sprintf("OmniMail-macos-universal-%s.dmg", strings.TrimSpace(rawTag))
	altNorm := fmt.Sprintf("OmniMail-macos-universal-%s.dmg", normVer)

	for i := range assets {
		a := &assets[i]
		name := strings.TrimSpace(a.Name)
		low := strings.ToLower(name)
		if low == "sha256sums.txt" || strings.HasSuffix(low, "sha256sums.txt") {
			sumsURL = strings.TrimSpace(a.BrowserDownloadURL)
			continue
		}
		if strings.EqualFold(name, canonical) || strings.EqualFold(name, altRaw) || strings.EqualFold(name, altNorm) {
			dmgAsset = a
			continue
		}
		if dmgAsset == nil && strings.HasSuffix(low, ".dmg") &&
			(strings.Contains(low, "omnimail-macos-universal") || strings.Contains(low, "macos") || strings.Contains(low, "darwin")) {
			dmgAsset = a
		}
	}
	if dmgAsset == nil {
		return "", "", 0, sumsURL
	}
	return strings.TrimSpace(dmgAsset.Name), strings.TrimSpace(dmgAsset.BrowserDownloadURL), dmgAsset.Size, sumsURL
}

func matchWindowsAssets(rawTag string, normVer string, assets []ghAsset) (string, string, int64, string) {
	var exeAsset *ghAsset
	var sumsURL string
	canonical := InstallerAssetFileNameForOS(rawTag, "windows")
	altRaw := fmt.Sprintf("OmniMail-windows-Setup-%s.exe", strings.TrimSpace(rawTag))
	legacyExact := fmt.Sprintf("OmniMail-Setup-%s-windows-amd64.exe", normVer)

	for i := range assets {
		a := &assets[i]
		name := strings.TrimSpace(a.Name)
		low := strings.ToLower(name)
		if low == "sha256sums.txt" || strings.HasSuffix(low, "sha256sums.txt") {
			sumsURL = strings.TrimSpace(a.BrowserDownloadURL)
			continue
		}
		if strings.EqualFold(name, canonical) || strings.EqualFold(name, altRaw) || strings.EqualFold(name, legacyExact) {
			exeAsset = a
			continue
		}
		if exeAsset == nil && strings.HasSuffix(low, ".exe") &&
			(strings.Contains(low, "omnimail-windows-setup") || strings.Contains(low, "windows-amd64") || strings.Contains(low, "setup")) {
			exeAsset = a
		}
	}
	if exeAsset == nil {
		return "", "", 0, sumsURL
	}
	return strings.TrimSpace(exeAsset.Name), strings.TrimSpace(exeAsset.BrowserDownloadURL), exeAsset.Size, sumsURL
}
