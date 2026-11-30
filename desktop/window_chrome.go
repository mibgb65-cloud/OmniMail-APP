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
