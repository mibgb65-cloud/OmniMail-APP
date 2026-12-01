//go:build darwin

package main

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

// showSystemToast 从标准输入传递已转义的文本，避免将验证码暴露在进程命令行中。
func showSystemToast(ctx context.Context, msg toastMessage) error {
	cleanTitle := limitToastText(sanitizeNotificationArg(msg.title), 120)
	if cleanTitle == "" {
		cleanTitle = "OmniMail"
	}
	cleanSub := limitToastText(sanitizeNotificationArg(msg.body), 240)

	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "/usr/bin/osascript", "-")
	cmd.Stdin = strings.NewReader("display notification " + appleScriptLiteral(cleanSub) + " with title " + appleScriptLiteral(cleanTitle) + "\n")
	if err := cmd.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return errors.New("macOS 通知中心响应超时，请稍后重试")
		}
		return errors.New("macOS 未接受这条通知，请检查「系统设置 → 通知 → OmniMail」权限")
	}
	return nil
}
