//go:build !bindings

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestCheckConnection(t *testing.T) {
	if got := (&DesktopService{}).CheckConnection(); got != "已成功连接 OmniMail 桌面后端。" {
		t.Fatalf("后端返回了非预期的连通状态：%q", got)
	}
}

func TestEmbeddedFrontend(t *testing.T) {
	t.Setenv("FRONTEND_DEVSERVER_URL", "")
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	application.AssetFileServerFS(assets).ServeHTTP(response, request)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "<title>OmniMail</title>") {
		t.Fatalf("内嵌前端首页不可用：HTTP %d", response.Code)
	}
}

func TestBootstrapAndPreferencesLifecycle(t *testing.T) {
	root := t.TempDir()
	store := &DesktopStateStore{
		configRoot: filepath.Join(root, "appdata"),
		localRoot:  filepath.Join(root, "localappdata"),
		installDir: filepath.Join(root, "ProgramFiles", "OmniMail"),
	}
	svc := NewDesktopService(store, LaunchIntent{MailtoURL: "mailto:hello@studio.example"})

	state := svc.GetBootstrapState()
	if state.Bootstrap.Initialized {
		t.Fatal("初始状态不应标记为 initialized")
	}
	if state.LaunchIntent.MailtoURL != "mailto:hello@studio.example" {
		t.Fatalf("首次读取应携带启动意图：%q", state.LaunchIntent.MailtoURL)
	}

	customData := filepath.Join(root, "DDrive", "OmniMailData")
	done, err := svc.CompleteInitialSetup(InitialSetupInput{
		DataDir: customData,
		Preferences: DesktopPreferences{
			ThemePreference: "dark",
			ResolvedTheme:   "dark",
			Language:        "zh-CN",
			CloseToTray:     false,
			LaunchAtStartup: true,
		},
	})
	if err != nil {
		t.Fatalf("完成初始化引导失败：%v", err)
	}
	if !done.Bootstrap.Initialized || done.Bootstrap.DataDir != customData {
		t.Fatalf("bootstrap.json 数据目录未更新：%+v", done.Bootstrap)
	}

	rawBoot, err := os.ReadFile(store.bootstrapFilePath())
	if err != nil {
		t.Fatalf("读取 bootstrap.json 失败：%v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(rawBoot, &fields); err != nil || len(fields) < 2 || len(fields) > 4 {
		t.Fatalf("bootstrap.json 应仅包含不超过 4 个极简引导字段：%s", string(rawBoot))
	}

	if svc.SaveThemePreference("invalid-theme") {
		t.Fatal("非法主题参数不应通过可信边界校验")
	}
}

func TestWindowGeometryAndLaunchFlags(t *testing.T) {
	clamped := normalizeWindowGeometry(WindowGeometryState{
		X: -32000, Y: -32000, Width: 640, Height: 480, HasPos: true, Maximised: true,
	})
	if clamped.Width < 960 || clamped.Height < 640 || clamped.HasPos {
		t.Fatalf("窗口尺寸或异常最小化坐标未正确修正：%+v", clamped)
	}
	if !isSilentAutostart([]string{"--autostart"}) || isSilentAutostart([]string{"--normal"}) {
		t.Fatal("静默启动参数识别异常")
	}
	emlPath := filepath.Join(t.TempDir(), "invite.ics")
	intent := extractLaunchIntent([]string{"mailto:team@omni.example", emlPath})
	if intent.MailtoURL != "mailto:team@omni.example" || intent.FilePath != emlPath {
		t.Fatalf("启动协议/文件关联参数解析错误：%+v", intent)
	}
	if !shouldHideMainWindowOnBoot([]string{"--autostart", "--silent-tray"}, DesktopPreferences{}) {
		t.Fatal("--silent-tray 参数应静默隐藏主窗口至托盘")
	}
	if shouldHideMainWindowOnBoot([]string{"--autostart"}, DesktopPreferences{SilentStartToTray: false}) {
		t.Fatal("未开启静默托盘时仅 --autostart 不应强制隐藏主窗口")
	}
	if !isQuitExistingRequest([]string{"--quit-existing"}) {
		t.Fatal("安装器温和退出参数识别失败")
	}
	if shouldWakeOnSecondInstance([]string{"OmniMail.exe", "--autostart", "--silent-tray"}) {
		t.Fatal("静默自启的重复实例不应唤醒主窗口")
	}
	if !shouldWakeOnSecondInstance([]string{"OmniMail.exe", "mailto:hello@example.test"}) {
		t.Fatal("普通启动应唤醒主窗口")
	}
}

func TestDualTrackVersionComparisonAndBuildInfo(t *testing.T) {
	origVer, origCh, origBt := AppVersion, ReleaseChannel, BuildTime
	t.Cleanup(func() {
		AppVersion, ReleaseChannel, BuildTime = origVer, origCh, origBt
	})

	AppVersion, ReleaseChannel, BuildTime = "v0.0.1.beta.1", "beta", "2026-11-23T10:30:00Z"
	if info := (&DesktopService{}).GetAppBuildInfo(); info.Version != "v0.0.1.beta.1" || info.Channel != "beta" || info.IsAlpha || !info.IsBeta || !info.IsPrerelease {
		t.Fatalf("Beta 构建信息解析异常：%+v", info)
	}
	for _, ch := range []string{"", "alpha"} {
		AppVersion, ReleaseChannel = "v0.0.2-alpha.1", ch
		if info := (&DesktopService{}).GetAppBuildInfo(); info.Channel != "alpha" || !info.IsAlpha || info.IsBeta || !info.IsPrerelease {
			t.Fatalf("Alpha 构建信息解析异常(ch=%q)：%+v", ch, info)
		}
	}
	if !isNewerReleaseVersion("v0.0.1.beta.1", "v0.0.1.beta.2") || !isNewerReleaseVersion("v0.0.1.beta.2", "v0.0.1") {
		t.Fatal("Beta 与同主版本正式版升级判定异常")
	}
	if isNewerReleaseVersion("v0.0.1", "v0.0.1.beta.9") || !isNewerReleaseVersion("v0.0.1", "v0.0.2.beta.1") {
		t.Fatal("跨版本 Beta 升级边界判定异常")
	}
	if !isNewerReleaseVersion("v0.0.2-alpha.1", "v0.0.2-beta.1") || !isNewerReleaseVersion("v0.0.2-alpha.1", "v0.0.2") {
		t.Fatal("Alpha 升级至同版本 Beta 或正式版判定异常")
	}
}
