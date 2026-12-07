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
	return matchPlatformAssetsWithFormat(goos, goarch, "", rawTag, normVer, assets)
}

func matchPlatformAssetsWithFormat(
	goos string,
	goarch string,
	linuxFormat string,
	rawTag string,
	normVer string,
	assets []ghAsset,
) (string, string, int64, string) {
	switch resolveTargetOS(goos) {
	case "darwin":
		return matchDarwinAssets(rawTag, normVer, assets)
	case "linux":
		return matchLinuxAssetsWithFormat(resolveTargetArch(goarch), linuxFormat, rawTag, normVer, assets)
	default:
		return matchWindowsAssets(rawTag, normVer, assets)
	}
}

func matchLinuxAssets(arch string, rawTag string, normVer string, assets []ghAsset) (string, string, int64, string) {
	return matchLinuxAssetsWithFormat(arch, "", rawTag, normVer, assets)
}

func matchLinuxAssetsWithFormat(
	arch string,
	linuxFormat string,
	rawTag string,
	normVer string,
	assets []ghAsset,
) (string, string, int64, string) {
	var sumsURL string
	for i := range assets {
		low := strings.ToLower(strings.TrimSpace(assets[i].Name))
		if low == "sha256sums.txt" || strings.HasSuffix(low, "sha256sums.txt") {
			sumsURL = strings.TrimSpace(assets[i].BrowserDownloadURL)
			break
		}
	}

	preferred := NormalizeLinuxPackageFormat(linuxFormat)
	if preferred == "" {
		preferred = DetectRuntimeLinuxPackageFormat()
	}
	candidates := []string{preferred}
	for _, fallback := range []string{LinuxFormatAppImage, LinuxFormatDeb, LinuxFormatArch} {
		if fallback != preferred {
			candidates = append(candidates, fallback)
		}
	}

	for _, fmtName := range candidates {
		if matched := pickLinuxAssetByFormat(arch, fmtName, rawTag, normVer, assets); matched != nil {
			return strings.TrimSpace(matched.Name), strings.TrimSpace(matched.BrowserDownloadURL), matched.Size, sumsURL
		}
	}
	return "", "", 0, sumsURL
}

func pickLinuxAssetByFormat(arch string, fmtName string, rawTag string, normVer string, assets []ghAsset) *ghAsset {
	ext := LinuxPackageExt(fmtName)
	extLow := strings.ToLower(ext)
	canonical := InstallerAssetFileNameForLinuxFormat(rawTag, "linux", arch, fmtName)
	altRaw := fmt.Sprintf("OmniMail-linux-%s-%s%s", arch, strings.TrimSpace(rawTag), ext)
	altNorm := fmt.Sprintf("OmniMail-linux-%s-%s%s", arch, normVer, ext)
	archToken := "linux-" + arch

	var fuzzy *ghAsset
	for i := range assets {
		a := &assets[i]
		name := strings.TrimSpace(a.Name)
		low := strings.ToLower(name)
		if strings.EqualFold(name, canonical) || strings.EqualFold(name, altRaw) || strings.EqualFold(name, altNorm) {
			return a
		}
		if fuzzy == nil && strings.HasSuffix(low, extLow) && strings.Contains(low, archToken) {
			fuzzy = a
		}
	}
	return fuzzy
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
