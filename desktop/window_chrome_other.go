//go:build !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// applyPlatformWindowChrome 在非 macOS 平台不改变窗口外壳：
// Windows 与 Linux 继续使用无边框窗口配合自绘窗口控件。
func applyPlatformWindowChrome(_ *application.WebviewWindowOptions) {}
