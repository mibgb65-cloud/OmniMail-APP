//go:build darwin && !ios

package main

import _ "embed"

// macAppIconPNG 是 macOS 浅色模式专用图标：1024 画布内保留 824 的图形内容与四周透明留白，
// 与系统 Dock 图标网格一致，避免视觉上比其它应用偏大。
//
//go:embed build/darwin/appicon.png
var macAppIconPNG []byte

// macAppIconDarkPNG 是 macOS 深色模式专用图标，画布与留白规格与浅色图标严格对齐。
//
//go:embed build/darwin/appicon-dark.png
var macAppIconDarkPNG []byte

// appIconForPlatform 返回当前平台启动默认应用图标。
func appIconForPlatform() []byte {
	return macAppIconPNG
}

// appIconForTheme 根据系统浅色/深色外观返回对应的 macOS Dock 图标。
func appIconForTheme(dark bool) []byte {
	if dark && len(macAppIconDarkPNG) > 0 {
		return macAppIconDarkPNG
	}
	return macAppIconPNG
}
