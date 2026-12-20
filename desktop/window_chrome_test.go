package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// assertMacWindowShell 断言窗口走「原生标题栏 + 不透明页面」外壳：
// 保留系统红绿灯与原生圆角，顶栏覆盖标题栏后仍有可拖拽区域，
// 且不启用任何窗口级半透明材质（页面不透明底色会盖住玻璃层，只会让整窗发灰）。
//
// 本测试不限定平台：MacWindow 字段在所有平台都可用，因此可以在 Windows / Linux 的
// CI 上直接校验 darwin 分支的参数，避免只在 macOS 上才发现断言失效。
func assertMacWindowShell(t *testing.T, opts application.WebviewWindowOptions) {
	t.Helper()
	if opts.Frameless {
		t.Fatal("macOS 主窗口应使用原生窗口框架，否则红绿灯按钮会被隐藏")
	}
	if opts.Mac.TitleBar != application.MacTitleBarHidden {
		t.Fatalf("macOS 主窗口应使用隐藏标题的透明标题栏，实际为 %+v", opts.Mac.TitleBar)
	}
	if opts.Mac.InvisibleTitleBarHeight != macTitleDragRegionHeight {
		t.Fatalf("顶栏覆盖标题栏后必须保留可拖拽区域，got=%v", opts.Mac.InvisibleTitleBarHeight)
	}
	// 只允许默认的不透明背景：Transparent / Translucent / LiquidGlass 都会让
	// 页面底色透出或被 Wails 重新挂进玻璃层，文字随之被光栅化而发虚。
	if opts.Mac.Backdrop != application.MacBackdropNormal {
		t.Fatalf("窗口背景必须保持不透明，got=%v", opts.Mac.Backdrop)
	}
}

func TestMacMainWindowUsesNativeTrafficLights(t *testing.T) {
	opts := mainWindowOptionsForOS("darwin", WindowGeometryState{Width: 1280, Height: 760}, "light", false, false)
	if !opts.EnableFileDrop {
		t.Fatal("macOS 主窗口应启用 EnableFileDrop 以支持写信与对话拖拽附件")
	}
	assertMacWindowShell(t, opts)
}

func TestWindowsMainWindowKeepsFramelessChrome(t *testing.T) {
	opts := mainWindowOptionsForOS("windows", WindowGeometryState{Width: 1280, Height: 760}, "light", false, false)
	if !opts.EnableFileDrop {
		t.Fatal("Windows 主窗口应启用 EnableFileDrop 以支持写信与对话拖拽附件")
	}
	if !opts.Frameless {
		t.Fatal("Windows 主窗口应保持无边框一体式顶栏")
	}
	if opts.Windows.DisableFramelessWindowDecorations {
		t.Fatal("Windows 主窗口应保留原生圆角与 Aero 阴影装饰")
	}
	if !opts.Windows.NonClientRegionSupport || opts.Windows.WebView2CompositionHosting == hasWindowsTouchscreen() {
		t.Fatalf("Windows 主窗口应开启非客户区支持并按触屏能力选择托管方式，got=%+v", opts.Windows)
	}
	if opts.Windows.Theme != application.Light {
		t.Fatalf("Windows 浅色主题映射错误，got=%v", opts.Windows.Theme)
	}
	darkOpts := mainWindowOptionsForOS("windows", WindowGeometryState{Width: 1280, Height: 760}, "dark", false, false)
	if darkOpts.Windows.Theme != application.Dark {
		t.Fatalf("Windows 深色主题映射错误，got=%v", darkOpts.Windows.Theme)
	}
	// MacWindow 内含 map，不能整体比较，只校验本仓库会写入的三个字段保持零值
	if opts.Mac.TitleBar != (application.MacTitleBar{}) ||
		opts.Mac.InvisibleTitleBarHeight != 0 ||
		opts.Mac.Backdrop != 0 {
		t.Fatalf("Windows 主窗口不应写入 macOS 窗口参数，got=%+v", opts.Mac)
	}
}

func TestWindowsTouchscreenUsesWindowedWebView(t *testing.T) {
	var opts application.WebviewWindowOptions
	applyWindowsWindowChrome(&opts, "light", false)
	if !opts.Windows.WebView2CompositionHosting {
		t.Fatal("纯鼠标设备应使用合成托管以适配 Snap Layouts")
	}
	applyWindowsWindowChrome(&opts, "light", true)
	if opts.Windows.WebView2CompositionHosting || !opts.Frameless || !opts.Windows.NonClientRegionSupport {
		t.Fatal("触屏设备应使用原生子窗口并保留一体式顶栏")
	}
}

func TestApplyMacWindowChromeOverridesFrameless(t *testing.T) {
	opts := application.WebviewWindowOptions{Frameless: true}
	applyMacWindowChrome(&opts)
	assertMacWindowShell(t, opts)
}

func TestMacWindowKeepsOpaquePageForClearText(t *testing.T) {
	// 有窗口级材质时 Wails 会把 WKWebView 挂进 NSGlassEffectView 并重设图层；
	// 页面保持不透明才能保证文字始终按显示器原生分辨率绘制。
	opts := application.WebviewWindowOptions{Frameless: true}
	applyMacWindowChrome(&opts)
	if opts.Mac.LiquidGlass != (application.MacLiquidGlass{}) {
		t.Fatalf("Mac.LiquidGlass 应保持零值，got=%+v", opts.Mac.LiquidGlass)
	}
	if opts.Mac.Backdrop != 0 {
		t.Fatalf("macOS 主窗口不应设置任何窗口级材质，got=%v", opts.Mac.Backdrop)
	}
}

func TestLinuxMainWindowUsesNativeChromeAndOnDemandGPU(t *testing.T) {
	opts := mainWindowOptionsForOS("linux", WindowGeometryState{Width: 1280, Height: 760}, "dark", false, false)
	if !opts.EnableFileDrop {
		t.Fatal("Linux 主窗口应启用 EnableFileDrop 以支持写信与对话拖拽附件")
	}
	if opts.Frameless {
		t.Fatal("Linux 主窗口应使用系统原生窗口框架，避免 Wayland/GTK 无边框缩放缺失")
	}
	if opts.Linux.WindowIsTranslucent {
		t.Fatal("Linux 主窗口应保持不透明背景")
	}
	if opts.Linux.WebviewGpuPolicy != application.WebviewGpuPolicyOnDemand {
		t.Fatalf("Linux WebKitGTK 应启用按需 GPU 加速，实际为 %v", opts.Linux.WebviewGpuPolicy)
	}
	if len(opts.Linux.Icon) == 0 {
		t.Fatal("Linux 主窗口应设置内嵌品牌图标")
	}
}
