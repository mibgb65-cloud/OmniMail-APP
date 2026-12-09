package updater

import "testing"

func TestThreeTrackVersionOrderingAndInstallerNames(t *testing.T) {
	if got := InstallerAssetFileName("v0.0.1"); got != "OmniMail-windows-Setup-v0.0.1.exe" {
		t.Fatalf("正式版安装包名不符合规范：%s", got)
	}
	if got := InstallerAssetFileName("v1.2.0-beta.1"); got != "OmniMail-windows-Setup-v1.2.0.beta.1.exe" {
		t.Fatalf("Beta 标签安装包名不符合规范：%s", got)
	}
	if got := InstallerAssetFileName("v1.2.0.beta.3"); got != "OmniMail-windows-Setup-v1.2.0.beta.3.exe" {
		t.Fatalf("Beta 点号安装包名不符合规范：%s", got)
	}
	if got := InstallerAssetFileName("v1.2.0-alpha.2"); got != "OmniMail-windows-Setup-v1.2.0.alpha.2.exe" {
		t.Fatalf("Alpha 标签安装包名不符合规范：%s", got)
	}

	chain := []string{
		"v1.2.0-alpha.1",
		"v1.2.0-alpha.2",
		"v1.2.0-beta.1",
		"v1.2.0.beta.2",
		"v1.2.0",
		"v1.2.1-alpha.1",
	}
	for i := 0; i < len(chain)-1; i++ {
		if !IsNewerVersion(chain[i], chain[i+1]) {
			t.Fatalf("版本序比较失败：期望 %s < %s", chain[i], chain[i+1])
		}
		if IsNewerVersion(chain[i+1], chain[i]) {
			t.Fatalf("版本反向比较失败：期望 !(%s < %s)", chain[i+1], chain[i])
		}
	}
	if NormalizeChannel("", "v1.2.0-alpha.1") != "alpha" {
		t.Fatal("v1.2.0-alpha.1 应推导为 alpha 通道")
	}
	if NormalizeChannel("", "v1.2.0-beta.1") != "beta" {
		t.Fatal("v1.2.0-beta.1 应推导为 beta 通道")
	}
}

func TestInstallerAssetFileNameForOS(t *testing.T) {
	cases := []struct {
		ver  string
		goos string
		arch string
		want string
	}{
		{"v0.2.0", "darwin", "arm64", "OmniMail-macos-universal-v0.2.0.dmg"},
		{"v0.2.0-beta.3", "darwin", "amd64", "OmniMail-macos-universal-v0.2.0.beta.3.dmg"},
		{"v0.2.0-alpha.2", "darwin", "arm64", "OmniMail-macos-universal-v0.2.0.alpha.2.dmg"},
		{"v0.2.0", "windows", "amd64", "OmniMail-windows-Setup-v0.2.0.exe"},
		{"v0.2.0-beta.3", "windows", "amd64", "OmniMail-windows-Setup-v0.2.0.beta.3.exe"},
		{"v0.2.0-alpha.2", "windows", "amd64", "OmniMail-windows-Setup-v0.2.0.alpha.2.exe"},
		{"v0.2.0", "linux", "amd64", "OmniMail-linux-amd64-v0.2.0.AppImage"},
		{"v0.2.0-beta.3", "linux", "arm64", "OmniMail-linux-arm64-v0.2.0.beta.3.AppImage"},
		{"v0.2.0-alpha.2", "linux", "amd64", "OmniMail-linux-amd64-v0.2.0.alpha.2.AppImage"},
	}
	for _, tc := range cases {
		if got := InstallerAssetFileNameForTarget(tc.ver, tc.goos, tc.arch); got != tc.want {
			t.Fatalf("InstallerAssetFileNameForTarget(%q, %q, %q) = %q, want %q", tc.ver, tc.goos, tc.arch, got, tc.want)
		}
	}

	linuxFmtCases := []struct {
		ver  string
		arch string
		fmt  string
		want string
	}{
		{"v0.2.0-beta.5", "amd64", "deb", "OmniMail-linux-amd64-v0.2.0.beta.5.deb"},
		{"v0.2.0-beta.5", "arm64", "archlinux", "OmniMail-linux-arm64-v0.2.0.beta.5.pkg.tar.zst"},
		{"v0.2.0-beta.5", "amd64", "appimage", "OmniMail-linux-amd64-v0.2.0.beta.5.AppImage"},
	}
	for _, tc := range linuxFmtCases {
		if got := InstallerAssetFileNameForLinuxFormat(tc.ver, "linux", tc.arch, tc.fmt); got != tc.want {
			t.Fatalf("InstallerAssetFileNameForLinuxFormat(%q, %q, %q) = %q, want %q", tc.ver, tc.arch, tc.fmt, got, tc.want)
		}
	}
}
