package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestMainWindowEstablishesNormalGeometryBeforeRestoringMaximised(t *testing.T) {
	geom := WindowGeometryState{X: 120, Y: 70, Width: 1280, Height: 760, HasPos: true, Maximised: true}
	opts := mainWindowOptions(geom, "light", false, false)
	if opts.StartState != application.WindowStateNormal || opts.InitialPosition != application.WindowXY {
		t.Fatal("原生窗口应先应用普通尺寸与坐标，待 WebView 就绪后再最大化")
	}
	if opts.X != geom.X || opts.Y != geom.Y || opts.Width != geom.Width || opts.Height != geom.Height {
		t.Fatal("普通窗口几何未保留")
	}
	if opts.Hidden || opts.URL != "/" {
		t.Fatal("普通冷启动不应带有静默标记")
	}

	opts = mainWindowOptions(geom, "light", true, true)
	if !opts.Hidden || opts.URL != "/?silent=1" || opts.StartState != application.WindowStateNormal {
		t.Fatal("静默启动应保持窗口隐藏并跳过开屏")
	}
}

func TestSilentWindowRestoresMaximisedOnlyAfterFirstShow(t *testing.T) {
	for _, hidden := range []bool{true, false} {
		r := newWindowMaximiseRestore(true, hidden)
		if !r.pending.Load() || r.claim() {
			t.Fatal("未就绪时应保留标记但不能提前最大化")
		}
		r.ready.Store(true)
		if hidden && r.claim() {
			t.Fatal("WebView 就绪后不可提前打开静默窗口")
		}
		r.visible.Store(true)
		if !r.claim() || r.claim() || !r.pending.Load() {
			t.Fatal("首次唤醒只允许一次最大化，期间保护持久化标记")
		}
		r.finished()
		if r.pending.Load() || r.claim() {
			t.Fatal("已完成的恢复不应重复执行")
		}
	}
}

func TestMainWindowOptionsPlatformBranchesAndBuildInfo(t *testing.T) {
	geom := WindowGeometryState{Width: 1440, Height: 900}

	winOpts := mainWindowOptionsForOS("windows", geom, "light", false, false)
	if !winOpts.Frameless {
		t.Fatal("Windows 主窗口应启用 Frameless 无边框自绘标题栏")
	}

	macOpts := mainWindowOptionsForOS("darwin", geom, "dark", false, false)
	if macOpts.Frameless {
		t.Fatal("macOS 主窗口必须设置 Frameless=false 以保留原生系统红绿灯")
	}
	// 顶栏直接覆盖标题栏：用 MacTitleBarHidden（不带工具栏）而不是 HiddenInset，
	// 否则工具栏会额外占位，顶栏与红绿灯的垂直间距无法压到 30pt 拖拽区。
	// 外壳参数的完整断言集中在 window_chrome_test.go，那里不限定平台。
	assertMacWindowShell(t, macOpts)

	info := (&DesktopService{}).GetAppBuildInfo()
	if info.Platform == "" || info.Arch == "" {
		t.Fatalf("GetAppBuildInfo() 必须返回非空 Platform 与 Arch：%+v", info)
	}
}
