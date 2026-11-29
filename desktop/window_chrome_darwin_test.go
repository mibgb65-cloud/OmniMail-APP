//go:build darwin && !ios

package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// assertNativeShell 断言窗口走「原生标题栏 + 不透明页面」外壳：
// 保留系统红绿灯与原生圆角，顶栏覆盖标题栏后仍有可拖拽区域，
// 且不启用任何窗口级半透明材质（页面不透明底色会盖住玻璃层，只会让整窗发灰）。
func assertNativeShell(t *testing.T, opts application.WebviewWindowOptions) {
	t.Helper()
	if opts.Frameless {
		t.Fatal("macOS 主窗口应使用原生窗口框架，否则红绿灯按钮会被隐藏")
	}
	if opts.Mac.TitleBar != application.MacTitleBarHidden {
		t.Fatal("macOS 主窗口应使用隐藏标题的透明标题栏")
	}
	if opts.Mac.InvisibleTitleBarHeight != macTitleDragRegionHeight {
		t.Fatalf("顶栏覆盖标题栏后必须保留可拖拽区域，got=%v", opts.Mac.InvisibleTitleBarHeight)
	}
	if opts.Mac.Backdrop == application.MacBackdropLiquidGlass ||
		opts.Mac.Backdrop == application.MacBackdropTranslucent {
		t.Fatal("不应启用窗口级半透明材质：页面不透明底色会盖住玻璃层导致整窗发灰")
	}
}

func TestMacMainWindowUsesNativeTrafficLights(t *testing.T) {
	opts := mainWindowOptions(WindowGeometryState{Width: 1280, Height: 760}, "light", false, false)
	assertNativeShell(t, opts)
}

func TestMacWindowChromeOverridesFramelessOption(t *testing.T) {
	opts := application.WebviewWindowOptions{Frameless: true}
	applyPlatformWindowChrome(&opts)
	assertNativeShell(t, opts)
}

func TestMacWindowKeepsOpaquePageForClearText(t *testing.T) {
	// 有窗口级材质时 Wails 会把 WKWebView 挂进 NSGlassEffectView 并重设图层；
	// 页面保持不透明才能保证文字始终按显示器原生分辨率绘制。
	opts := application.WebviewWindowOptions{Frameless: true}
	applyPlatformWindowChrome(&opts)
	if opts.Mac.LiquidGlass != (application.MacLiquidGlass{}) {
		t.Fatalf("Mac.LiquidGlass 应保持零值，got=%+v", opts.Mac.LiquidGlass)
	}
	if opts.Mac.Backdrop != 0 {
		t.Fatalf("macOS 主窗口不应设置任何窗口级材质，got=%v", opts.Mac.Backdrop)
	}
}
