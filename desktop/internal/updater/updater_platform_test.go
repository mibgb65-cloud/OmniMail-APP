package updater

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTriPlatformReleaseAssetMatchingAndSums(t *testing.T) {
	const (
		winName          = "OmniMail-windows-Setup-v0.2.0.beta.1.exe"
		macName          = "OmniMail-macos-universal-v0.2.0.beta.1.dmg"
		linuxDebAmdName  = "OmniMail-linux-amd64-v0.2.0.beta.1.deb"
		linuxDebArmName  = "OmniMail-linux-arm64-v0.2.0.beta.1.deb"
		linuxArchAmdName = "OmniMail-linux-amd64-v0.2.0.beta.1.pkg.tar.zst"
		linuxArchArmName = "OmniMail-linux-arm64-v0.2.0.beta.1.pkg.tar.zst"
		linuxAppAmdName  = "OmniMail-linux-amd64-v0.2.0.beta.1.AppImage"
		linuxAppArmName  = "OmniMail-linux-arm64-v0.2.0.beta.1.AppImage"
		winHash          = "1111111111111111111111111111111111111111111111111111111111111111"
		macHash          = "2222222222222222222222222222222222222222222222222222222222222222"
		linuxDebAmdHash  = "3333333333333333333333333333333333333333333333333333333333333333"
		linuxDebArmHash  = "4444444444444444444444444444444444444444444444444444444444444444"
		linuxArchAmdHash = "5555555555555555555555555555555555555555555555555555555555555555"
		linuxArchArmHash = "6666666666666666666666666666666666666666666666666666666666666666"
		linuxAppAmdHash  = "7777777777777777777777777777777777777777777777777777777777777777"
		linuxAppArmHash  = "8888888888888888888888888888888888888888888888888888888888888888"
	)

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/releases" {
			_ = json.NewEncoder(w).Encode([]map[string]any{{
				"tag_name":   "v0.2.0-beta.1",
				"draft":      false,
				"prerelease": true,
				"html_url":   "https://github.com/mibgb65-cloud/OmniMail-APP/releases/tag/v0.2.0-beta.1",
				"body":       "- 新增 Linux AppImage、Arch 与 DEB 支持",
				"assets": []map[string]any{
					{"name": winName, "browser_download_url": srvURL + "/dl/" + winName, "size": 7800000},
					{"name": macName, "browser_download_url": srvURL + "/dl/" + macName, "size": 9200000},
					{"name": linuxDebAmdName, "browser_download_url": srvURL + "/dl/" + linuxDebAmdName, "size": 8400000},
					{"name": linuxDebArmName, "browser_download_url": srvURL + "/dl/" + linuxDebArmName, "size": 8100000},
					{"name": linuxArchAmdName, "browser_download_url": srvURL + "/dl/" + linuxArchAmdName, "size": 8300000},
					{"name": linuxArchArmName, "browser_download_url": srvURL + "/dl/" + linuxArchArmName, "size": 8000000},
					{"name": linuxAppAmdName, "browser_download_url": srvURL + "/dl/" + linuxAppAmdName, "size": 9300000},
					{"name": linuxAppArmName, "browser_download_url": srvURL + "/dl/" + linuxAppArmName, "size": 9000000},
					{"name": "SHA256SUMS.txt", "browser_download_url": srvURL + "/dl/SHA256SUMS.txt", "size": 640},
				},
			}})
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	check := func(cfg CheckConfig, want string) {
		t.Helper()
		cfg.CurrentVersion = "v0.1.0"
		cfg.Channel = "beta"
		cfg.FeedURL = srv.URL + "/releases"
		res, err := CheckRelease(context.Background(), cfg)
		if err != nil || !res.HasUpdate || res.AssetName != want {
			t.Fatalf("CheckRelease(%+v) = %q (err=%v), want %q", cfg, res.AssetName, err, want)
		}
	}

	check(CheckConfig{TargetOS: "windows"}, winName)
	check(CheckConfig{TargetOS: "darwin"}, macName)
	check(CheckConfig{TargetOS: "linux", TargetArch: "amd64", LinuxFormat: "deb"}, linuxDebAmdName)
	check(CheckConfig{TargetOS: "linux", TargetArch: "arm64", LinuxFormat: "deb"}, linuxDebArmName)
	check(CheckConfig{TargetOS: "linux", TargetArch: "amd64", LinuxFormat: "archlinux"}, linuxArchAmdName)
	check(CheckConfig{TargetOS: "linux", TargetArch: "arm64", LinuxFormat: "archlinux"}, linuxArchArmName)
	check(CheckConfig{TargetOS: "linux", TargetArch: "amd64", LinuxFormat: "appimage"}, linuxAppAmdName)
	check(CheckConfig{TargetOS: "linux", TargetArch: "arm64", LinuxFormat: "appimage"}, linuxAppArmName)

	sumsContent := strings.Join([]string{
		winHash + "  " + winName,
		macHash + "  " + macName,
		linuxDebAmdHash + "  " + linuxDebAmdName,
		linuxDebArmHash + "  " + linuxDebArmName,
		linuxArchAmdHash + "  " + linuxArchAmdName,
		linuxArchArmHash + "  " + linuxArchArmName,
		linuxAppAmdHash + "  " + linuxAppAmdName,
		linuxAppArmHash + "  " + linuxAppArmName,
	}, "\n")

	for _, tc := range []struct {
		name string
		goos string
		want string
	}{
		{winName, "windows", winHash},
		{macName, "darwin", macHash},
		{linuxDebAmdName, "linux", linuxDebAmdHash},
		{linuxArchArmName, "linux", linuxArchArmHash},
		{linuxAppAmdName, "linux", linuxAppAmdHash},
	} {
		if got, err := ParseSHA256SumsForOS(sumsContent, tc.name, tc.goos); err != nil || got != tc.want {
			t.Fatalf("ParseSHA256SumsForOS(%q, %q) = %q, err=%v, want %q", tc.name, tc.goos, got, err, tc.want)
		}
	}
	if _, err := ParseSHA256SumsForOS(sumsContent, winName, "linux"); err == nil {
		t.Fatal("Linux 模式应拒绝 .exe 目标资产")
	}
}

func TestPlatformSanitizeTempDirAndLinuxEnvDetect(t *testing.T) {
	for _, validLinux := range []string{
		"OmniMail-linux-amd64-v0.2.0.deb",
		"OmniMail-linux-amd64-v0.2.0.pkg.tar.zst",
		"OmniMail-linux-arm64-v0.2.0.AppImage",
	} {
		if _, err := SanitizeAssetFileNameForOS(validLinux, "linux"); err != nil {
			t.Fatalf("合法 Linux 文件名 %q 被误拒：%v", validLinux, err)
		}
	}
	if _, err := SanitizeAssetFileNameForOS("OmniMail-macos-universal-v0.2.0.dmg", "darwin"); err != nil {
		t.Fatalf("合法 macOS .dmg 文件名被误拒：%v", err)
	}
	if _, err := SanitizeAssetFileNameForOS("OmniMail-windows-Setup-v0.2.0.exe", "linux"); err == nil {
		t.Fatal("Linux 模式必须拦截 .exe 后缀")
	}
	if _, err := SanitizeAssetFileNameForOS("../OmniMail-linux-amd64-v0.2.0.AppImage", "linux"); err == nil {
		t.Fatal("必须拦截路径穿越文件名")
	}

	_ = os.MkdirAll(UpdatesTempDir(), 0o700)
	for _, fn := range []string{"unit-test.deb", "unit-test.pkg.tar.zst", "unit-test.AppImage"} {
		fp := filepath.Join(UpdatesTempDir(), fn)
		if err := os.WriteFile(fp, []byte("pkg-stub"), 0o600); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(fp)
		if _, err := ValidateInstallerInTempDirForOS(fp, "linux"); err != nil {
			t.Fatalf("受控目录内的 %s 在 linux 下应通过校验：%v", fn, err)
		}
		if _, err := ValidateInstallerInTempDirForOS(fp, "windows"); err == nil {
			t.Fatalf("受控目录内的 %s 在 windows 下应被拒绝", fn)
		}
	}

	if got := classifyLinuxInstallEnv("/tmp/.mount_Omni/usr/bin/omnimail", "/home/u/Apps/OmniMail.AppImage", "ID=fedora\n", nil, nil); got.InstallMode != InstallModeAppImage {
		t.Fatalf("APPIMAGE 环境变量存在时应识别为 AppImage：%+v", got)
	}
	if got := classifyLinuxInstallEnv("/usr/bin/omnimail", "", "ID=cachyos\nID_LIKE=arch\n", func(string) bool { return false }, func(string) bool { return false }); got.InstallMode != InstallModeArch {
		t.Fatalf("Arch 派生发行版系统路径应识别为 ArchPackage：%+v", got)
	}
	if got := classifyLinuxInstallEnv("/usr/bin/omnimail", "", "ID=ubuntu\nID_LIKE=debian\n", nil, nil); got.InstallMode != InstallModeDeb {
		t.Fatalf("Ubuntu 系统路径应识别为 DebPackage：%+v", got)
	}
	if got := classifyLinuxInstallEnv("/home/u/bin/omnimail", "", "ID=fedora\n", nil, nil); got.InstallMode != "CurrentUser" || got.IsInstalled {
		t.Fatalf("用户目录绿色运行应识别为 CurrentUser：%+v", got)
	}
}
