//go:build !darwin

package main

// appIconForPlatform 返回当前平台启动默认应用图标；Windows/Linux 继续使用浅色基础图标。
func appIconForPlatform() []byte {
	return embeddedAppIconPNG
}

// appIconForTheme 根据系统浅色/深色外观返回对应的品牌图标。
func appIconForTheme(dark bool) []byte {
	if dark && len(embeddedAppIconDarkPNG) > 0 {
		return embeddedAppIconDarkPNG
	}
	return embeddedAppIconPNG
}
