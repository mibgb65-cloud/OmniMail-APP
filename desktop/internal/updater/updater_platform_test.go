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

func TestDualPlatformReleaseAssetMatchingAndSums(t *testing.T) {
	const (
		winName = "OmniMail-windows-Setup-v0.2.0.beta.1.exe"
		macName = "OmniMail-macos-universal-v0.2.0.beta.1.dmg"
		winHash = "1111111111111111111111111111111111111111111111111111111111111111"
		macHash = "2222222222222222222222222222222222222222222222222222222222222222"
	)

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"tag_name":   "v0.2.0-beta.1",
					"draft":      false,
					"prerelease": true,
					"html_url":   "https://github.com/mibgb65-cloud/OmniMail-APP/releases/tag/v0.2.0-beta.1",
					"body":       "- 新增 macOS Universal DMG 支持",
					"assets": []map[string]any{
						{"name": winName, "browser_download_url": srvURL + "/dl/" + winName, "size": 7800000},
						{"name": macName, "browser_download_url": srvURL + "/dl/" + macName, "size": 9200000},
						{"name": "SHA256SUMS.txt", "browser_download_url": srvURL + "/dl/SHA256SUMS.txt", "size": 210},
					},
				},
			})
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	winRes, err := CheckRelease(context.Background(), CheckConfig{
		CurrentVersion: "v0.1.0",
		Channel:        "beta",
		TargetOS:       "windows",
		FeedURL:        srv.URL + "/releases",
	})
	if err != nil || !winRes.HasUpdate || winRes.AssetName != winName {
		t.Fatalf("TargetOS=windows 应精确命中 .exe 资产：res=%+v err=%v", winRes, err)
	}

	macRes, err := CheckRelease(context.Background(), CheckConfig{
		CurrentVersion: "v0.1.0",
		Channel:        "beta",
		TargetOS:       "darwin",
		FeedURL:        srv.URL + "/releases",
	})
	if err != nil || !macRes.HasUpdate || macRes.AssetName != macName {
		t.Fatalf("TargetOS=darwin 应精确命中 .dmg 资产：res=%+v err=%v", macRes, err)
	}

	sumsContent := strings.Join([]string{
		winHash + "  " + winName,
		macHash + "  " + macName,
	}, "\n")

	if got, err := ParseSHA256SumsForOS(sumsContent, winName, "windows"); err != nil || got != winHash {
		t.Fatalf("Windows SHA256 解析失败：got=%q err=%v", got, err)
	}
	if got, err := ParseSHA256SumsForOS(sumsContent, macName, "darwin"); err != nil || got != macHash {
		t.Fatalf("macOS SHA256 解析失败：got=%q err=%v", got, err)
	}
	if got, err := ParseSHA256SumsForOS(sumsContent, "", "darwin"); err != nil || got != macHash {
		t.Fatalf("macOS 空资产名唯一 .dmg 匹配失败：got=%q err=%v", got, err)
	}
	if _, err := ParseSHA256SumsForOS(sumsContent, winName, "darwin"); err == nil {
		t.Fatal("macOS 模式应拒绝 .exe 目标资产")
	}
}

func TestPlatformSanitizeAndTempDirValidation(t *testing.T) {
	if _, err := SanitizeAssetFileNameForOS("OmniMail-macos-universal-v0.2.0.dmg", "darwin"); err != nil {
		t.Fatalf("合法 macOS .dmg 文件名被误拒：%v", err)
	}
	if _, err := SanitizeAssetFileNameForOS("OmniMail-windows-Setup-v0.2.0.exe", "darwin"); err == nil {
		t.Fatal("macOS 模式必须拦截 .exe 后缀")
	}
	if _, err := SanitizeAssetFileNameForOS("../OmniMail-macos-universal-v0.2.0.dmg", "darwin"); err == nil {
		t.Fatal("必须拦截路径穿越文件名")
	}
	if _, err := SanitizeAssetFileNameForOS("OmniMail-macos-universal-v0.2.0.dmg", "windows"); err == nil {
		t.Fatal("Windows 模式必须拦截 .dmg 后缀")
	}

	_ = os.MkdirAll(UpdatesTempDir(), 0o700)
	dmgFile := filepath.Join(UpdatesTempDir(), "test-unit-macos.dmg")
	if err := os.WriteFile(dmgFile, []byte("udzo-stub"), 0o600); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(dmgFile)

	if _, err := ValidateInstallerInTempDirForOS(dmgFile, "darwin"); err != nil {
		t.Fatalf("受控目录内的 .dmg 在 darwin 下应通过校验：%v", err)
	}
	if _, err := ValidateInstallerInTempDirForOS(dmgFile, "windows"); err == nil {
		t.Fatal("受控目录内的 .dmg 在 windows 下应被拒绝")
	}
}
