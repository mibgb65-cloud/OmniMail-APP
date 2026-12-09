//go:build darwin && !ios

package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"omnimail/internal/events"
)

type darwinNotificationClient interface {
	ServiceStartup(ctx context.Context, options application.ServiceOptions) error
	CheckNotificationAuthorization() (bool, error)
	RequestNotificationAuthorization() (bool, error)
	SendNotification(options notifications.NotificationOptions) error
	OnNotificationResponse(callback func(result notifications.NotificationResult))
}

var (
	macNotifyMu      sync.Mutex
	macNotifyAuthMu  sync.Mutex
	macNotifyStarted bool
	macNotifyReady   bool
	macNotifyClient  darwinNotificationClient = notifications.New()
	macNotifySeq     atomic.Uint64
	macNotifyOSAFn   = sendMacOSAScriptToast
)

// initDarwinNotificationCenter 在 .app Bundle 环境下启用原生 UNUserNotificationCenter，
// 使系统通知横幅与通知中心展示 OmniMail 正式应用图标，并支持点击唤醒与邮件直达。
func initDarwinNotificationCenter(app *application.App, svc *DesktopService) {
	macNotifyMu.Lock()
	defer macNotifyMu.Unlock()
	if macNotifyClient == nil {
		return
	}
	macNotifyClient.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil || svc == nil {
			return
		}
		svc.wakeForActivation()
		svc.forwardLaunchIntent(app, launchIntentFromMacUserInfo(result.Response.UserInfo))
	})
	if macNotifyStarted {
		return
	}
	macNotifyStarted = true
	if err := macNotifyClient.ServiceStartup(context.Background(), application.ServiceOptions{}); err == nil {
		macNotifyReady = true
	}
}

func showSystemToast(ctx context.Context, msg toastMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cleanTitle := limitToastText(sanitizeNotificationArg(msg.title), 120)
	if cleanTitle == "" {
		cleanTitle = "OmniMail"
	}
	cleanBody := limitToastText(sanitizeNotificationArg(msg.body), 240)

	ready, client := ensureDarwinNotificationReady()
	if !ready {
		// 非 .app 打包态（如本地开发裸二进制）无 CFBundleIdentifier，回退到 osascript 保持开发体验。
		return macNotifyOSAFn(ctx, cleanTitle, cleanBody)
	}
	if err := ensureDarwinNotificationAuth(ctx, client); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	opts := buildMacNotificationOptions(cleanTitle, cleanBody, msg.target, nextMacNotificationID())
	if err := client.SendNotification(opts); err != nil {
		return mapDarwinNotifyError(err)
	}
	return nil
}

func ensureDarwinNotificationReady() (bool, darwinNotificationClient) {
	macNotifyMu.Lock()
	defer macNotifyMu.Unlock()
	if macNotifyClient == nil {
		return false, nil
	}
	if !macNotifyStarted {
		macNotifyStarted = true
		if err := macNotifyClient.ServiceStartup(context.Background(), application.ServiceOptions{}); err == nil {
			macNotifyReady = true
		}
	}
	return macNotifyReady, macNotifyClient
}

func ensureDarwinNotificationAuth(ctx context.Context, client darwinNotificationClient) error {
	macNotifyAuthMu.Lock()
	defer macNotifyAuthMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	authorized, err := client.CheckNotificationAuthorization()
	if err != nil {
		return mapDarwinNotifyError(err)
	}
	if authorized {
		return nil
	}
	granted, err := client.RequestNotificationAuthorization()
	if err != nil {
		return mapDarwinNotifyError(err)
	}
	if !granted {
		return errors.New("macOS 未开启通知权限，请在「系统设置 → 通知 → OmniMail」中允许通知")
	}
	return nil
}

func nextMacNotificationID() string {
	return fmt.Sprintf("omnimail-%d-%d", time.Now().UnixMilli(), macNotifySeq.Add(1))
}

func buildMacNotificationOptions(title, body string, target events.OpenMailIntent, id string) notifications.NotificationOptions {
	opts := notifications.NotificationOptions{
		ID:    id,
		Title: title,
		Body:  body,
	}
	if target.Valid() {
		opts.Data = map[string]any{
			"profileId": target.ProfileID,
			"accountId": target.AccountID,
			"mailId":    target.MailID,
		}
	}
	return opts
}

func launchIntentFromMacUserInfo(info map[string]any) LaunchIntent {
	if len(info) == 0 {
		return LaunchIntent{WakeOnly: true}
	}
	profileID, _ := info["profileId"].(string)
	accountID, _ := info["accountId"].(string)
	mailID, _ := info["mailId"].(string)
	target := events.OpenMailIntent{
		ProfileID: strings.TrimSpace(profileID),
		AccountID: strings.TrimSpace(accountID),
		MailID:    strings.TrimSpace(mailID),
	}
	if !target.Valid() {
		return LaunchIntent{WakeOnly: true}
	}
	return LaunchIntent{OpenMail: &target}
}

func mapDarwinNotifyError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("macOS 通知中心响应超时，请稍后重试")
	}
	return errors.New("macOS 未接受这条通知，请检查「系统设置 → 通知 → OmniMail」权限")
}

// sendMacOSAScriptToast 从标准输入传递已转义文本，避免将验证码暴露在进程命令行中。
func sendMacOSAScriptToast(ctx context.Context, cleanTitle, cleanBody string) error {
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "/usr/bin/osascript", "-")
	cmd.Stdin = strings.NewReader("display notification " + appleScriptLiteral(cleanBody) + " with title " + appleScriptLiteral(cleanTitle) + "\n")
	if err := cmd.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return errors.New("macOS 通知中心响应超时，请稍后重试")
		}
		return errors.New("macOS 未接受这条通知，请检查「系统设置 → 通知 → OmniMail」权限")
	}
	return nil
}
