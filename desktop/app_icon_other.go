//go:build !darwin

package main

// appIconForPlatform 返回当前平台应使用的应用图标；Windows/Linux 继续使用原始图标。
func appIconForPlatform() []byte {
	return embeddedAppIconPNG
}
