//go:build windows

package main

import (
	"os"
	"strings"
	"time"
)

func isToastCOMActivatorLaunch(args []string) bool {
	for _, raw := range args {
		if strings.EqualFold(strings.TrimSpace(raw), toastCOMActivatorFlag) {
			return true
		}
	}
	return false
}

// runToastCOMRelayIfRunning 在主实例已处于不同完整性级别（如管理员提权态）时，
// 由 DCOM 拉起的普通权限中继进程承接 INotificationActivationCallback 回调并通过 WM_COPYDATA 转发给主实例。
func runToastCOMRelayIfRunning() bool {
	hwnd, pid, _ := findPrimaryInstanceWindow()
	if hwnd == 0 || pid == 0 || pid == uint32(os.Getpid()) {
		return false
	}
	done := make(chan string, 1)
	stop := startDesktopToastActivator(func(invokedArgs string) {
		select {
		case done <- invokedArgs:
		default:
		}
	})
	defer stop()

	var invoked string
	select {
	case invoked = <-done:
	case <-time.After(8 * time.Second):
		invoked = wakeToastURI
	}
	if strings.TrimSpace(invoked) == "" {
		invoked = wakeToastURI
	}
	// 短暂留出时间让 DCOM 收到 Activate 返回 S_OK，再把激活意图转发至主实例。
	time.Sleep(40 * time.Millisecond)
	if h, p, _ := findPrimaryInstanceWindow(); h != 0 && p != 0 && p != uint32(os.Getpid()) {
		wakeAllowForeground.Call(uintptr(p))
		_ = forwardToMessageWindow(h, []string{toastActivationFlag, invoked})
	}
	return true
}
