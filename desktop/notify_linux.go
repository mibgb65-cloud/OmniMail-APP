//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"omnimail/internal/events"
)

type linuxNotificationClient interface {
	ServiceStartup(ctx context.Context, options application.ServiceOptions) error
	SendNotification(options notifications.NotificationOptions) error
	OnNotificationResponse(callback func(result notifications.NotificationResult))
}

var (
	linuxNotifyMu      sync.Mutex
	linuxNotifyStarted bool
	linuxNotifyReady   bool
	linuxNotifyClient  linuxNotificationClient = notifications.New()
	linuxNotifySeq     atomic.Uint64
	linuxNotifySendFn  = sendLinuxNotifySendFallback
)

func initLinuxNotificationCenter(app *application.App, svc *DesktopService) {
	linuxNotifyMu.Lock()
	defer linuxNotifyMu.Unlock()
	if linuxNotifyClient == nil {
		return
	}
	linuxNotifyClient.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil || svc == nil {
			return
		}
		svc.wakeForActivation()
		svc.forwardLaunchIntent(app, launchIntentFromLinuxUserInfo(result.Response.UserInfo))
	})
	if linuxNotifyStarted {
		return
	}
	linuxNotifyStarted = true
	if err := linuxNotifyClient.ServiceStartup(context.Background(), application.ServiceOptions{}); err == nil {
		linuxNotifyReady = true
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
	iconPath, _ := ensureLinuxToastIconFile(isPlatformDarkMode(application.Get()))

	ready, client := ensureLinuxNotificationReady()
	if ready && client != nil {
		opts := buildLinuxNotificationOptions(cleanTitle, cleanBody, iconPath, msg.target, nextLinuxNotificationID())
		if err := client.SendNotification(opts); err == nil {
			return nil
		}
	}
	return linuxNotifySendFn(ctx, cleanTitle, cleanBody, iconPath)
}

func ensureLinuxNotificationReady() (bool, linuxNotificationClient) {
	linuxNotifyMu.Lock()
	defer linuxNotifyMu.Unlock()
	if linuxNotifyClient == nil {
		return false, nil
	}
	if !linuxNotifyStarted && application.Get() != nil {
		linuxNotifyStarted = true
		if err := linuxNotifyClient.ServiceStartup(context.Background(), application.ServiceOptions{}); err == nil {
			linuxNotifyReady = true
		}
	}
	return linuxNotifyReady, linuxNotifyClient
}

func nextLinuxNotificationID() string {
	return fmt.Sprintf("omnimail-%d-%d", time.Now().UnixMilli(), linuxNotifySeq.Add(1))
}

func buildLinuxNotificationOptions(title, body, iconPath string, target events.OpenMailIntent, id string) notifications.NotificationOptions {
	opts := notifications.NotificationOptions{
		ID:    id,
		Title: title,
		Body:  body,
	}
	if strings.TrimSpace(iconPath) != "" {
		opts.Attachments = []notifications.NotificationAttachment{{Path: iconPath}}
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

func launchIntentFromLinuxUserInfo(info map[string]any) LaunchIntent {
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

func ensureLinuxToastIconFile(dark bool) (string, error) {
	iconBytes := appIconForTheme(dark)
	if len(iconBytes) == 0 {
		return "", nil
	}
	dir := filepath.Join(os.TempDir(), "OmniMail")
	if cacheDir, err := os.UserCacheDir(); err == nil && strings.TrimSpace(cacheDir) != "" {
		dir = filepath.Join(cacheDir, "OmniMail")
	}
	name := "toast-icon-light.png"
	if dark {
		name = "toast-icon-dark.png"
	}
	target := filepath.Join(dir, name)
	if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, iconBytes) {
		return target, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, iconBytes, 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return target, nil
}

func sendLinuxNotifySendFallback(ctx context.Context, cleanTitle, cleanBody, iconPath string) error {
	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return errors.New("当前 Linux 桌面会话未检测到 D-Bus 通知服务（org.freedesktop.Notifications）或 notify-send")
	}
	runCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	args := []string{"-a", "OmniMail"}
	if strings.TrimSpace(iconPath) != "" {
		args = append(args, "-i", iconPath)
	}
	args = append(args, "--", cleanTitle, cleanBody)
	if err := exec.CommandContext(runCtx, bin, args...).Run(); err != nil {
		return errors.New("Linux 桌面通知守护进程未接受这条通知，请检查系统通知服务状态")
	}
	return nil
}
