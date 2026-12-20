package main

import "github.com/wailsapp/wails/v3/pkg/application"

// macTitleDragRegionHeight 是顶栏覆盖原生标题栏后额外划出的可拖拽区域高度（逻辑像素）。
// 30pt 与 macOS 标题栏高度相当，既方便拖动窗口，又不会压到搜索框。
const macTitleDragRegionHeight = 30

// applyMacWindowChrome 把主窗口切换成 macOS 原生外壳。
//
// macOS 交给系统标题栏接管窗口装饰：保留红绿灯按钮，标题栏透明并与内容重叠，
// 圆角、阴影、拖拽与双击缩放全部由系统提供。这里刻意不使用任何窗口级半透明或
// 模糊材质：页面背景保持不透明，文字始终按显示器原生分辨率绘制，
// 不会出现位图重采样导致的发虚。
//
// application.MacWindow 在所有平台都是普通字段，因此本函数不按平台拆分文件，
// 便于在任意系统上用 mainWindowOptionsForOS("darwin", ...) 直接校验外壳参数；
// 非 darwin 的窗口仍由 Frameless 自绘控件负责，调用方只在 isMac 时进入这里。
func applyMacWindowChrome(opts *application.WebviewWindowOptions) {
	opts.Frameless = false
	opts.Mac.TitleBar = application.MacTitleBarHidden
	opts.Mac.InvisibleTitleBarHeight = macTitleDragRegionHeight
}

// Windows 一体式顶栏使用 WebView2 原生非客户区和前端标记的窗口控制区。
func applyWindowsWindowChrome(opts *application.WebviewWindowOptions, theme string, touchscreen bool) {
	opts.Frameless = true
	opts.Windows.DisableFramelessWindowDecorations = false
	opts.Windows.NonClientRegionSupport = true
	// Wails 3.1 合成托管仅转发鼠标消息。触屏设备由 WebView2 子窗口接收触摸和惯性滚动。
	opts.Windows.WebView2CompositionHosting = !touchscreen
	if theme == "dark" {
		opts.Windows.Theme = application.Dark
	} else {
		opts.Windows.Theme = application.Light
	}
}

// applyLinuxWindowChrome 把主窗口切换成 Linux (GTK / Wayland / X11) 原生外壳：
// 交给系统窗口管理器提供标题栏、边缘缩放、阴影与贴靠手势，并启用按需 GPU 加速与任务栏最小化图标。
func applyLinuxWindowChrome(opts *application.WebviewWindowOptions) {
	opts.Frameless = false
	opts.Linux.WindowIsTranslucent = false
	opts.Linux.WebviewGpuPolicy = application.WebviewGpuPolicyOnDemand
	opts.Linux.Icon = embeddedAppIconPNG
}
