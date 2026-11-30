//go:build darwin

package main

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

const macOSNotificationScript = `on run argv
	display notification (item 2 of argv) with title (item 1 of argv)
end run`

// showPrivacySystemToast 通过参数化 osascript argv 发送不含邮件正文的 macOS 原生通知（严防命令注入）。
func showPrivacySystemToast(ctx context.Context, title, subtitle string) error {
	cleanTitle := limitToastText(sanitizeNotificationArg(title), 120)
	if cleanTitle == "" {
		cleanTitle = "OmniMail"
	}
	cleanSub := limitToastText(sanitizeNotificationArg(subtitle), 240)

	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "/usr/bin/osascript", "-e", macOSNotificationScript, cleanTitle, cleanSub)
	if err := cmd.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return errors.New("macOS 通知中心响应超时，请稍后重试")
		}
		return errors.New("macOS 未接受这条通知，请检查「系统设置 → 通知 → OmniMail」权限")
	}
	return nil
}

func sanitizeNotificationArg(raw string) string {
	r := strings.NewReplacer("\r", " ", "\n", " ", "\x00", "")
	return strings.TrimSpace(r.Replace(raw))
}
