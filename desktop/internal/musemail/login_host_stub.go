//go:build !windows

package musemail

func newDefaultLoginWindow() (LoginWindow, error) {
	return nil, errUnsupported("内置登录窗口仅支持 Windows 桌面版")
}

func sweepStaleMuseWebViewDirs() {}
