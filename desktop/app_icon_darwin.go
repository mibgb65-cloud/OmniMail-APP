//go:build darwin && !ios

package main

import _ "embed"

// macAppIconPNG 是 macOS 专用图标：1024 画布内保留 824 的图形内容与四周透明留白，
// 与系统 Dock 图标网格一致，避免视觉上比其它应用偏大。
//
//go:embed build/darwin/appicon.png
var macAppIconPNG []byte

// appIconForPlatform 返回当前平台应使用的应用图标。
func appIconForPlatform() []byte {
	return macAppIconPNG
}
