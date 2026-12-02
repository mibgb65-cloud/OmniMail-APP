//go:build darwin && !ios

package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"omnimail/internal/events"
)

type fakeDarwinNotifyClient struct {
	startupErr  error
	authCheck   bool
	authCheckEr error
	authReq     bool
	authReqErr  error
	sendErr     error
	sent        []notifications.NotificationOptions
	cb          func(notifications.NotificationResult)
}

func (f *fakeDarwinNotifyClient) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	return f.startupErr
}

func (f *fakeDarwinNotifyClient) CheckNotificationAuthorization() (bool, error) {
	return f.authCheck, f.authCheckEr
}

func (f *fakeDarwinNotifyClient) RequestNotificationAuthorization() (bool, error) {
	return f.authReq, f.authReqErr
}

func (f *fakeDarwinNotifyClient) SendNotification(opts notifications.NotificationOptions) error {
	f.sent = append(f.sent, opts)
	return f.sendErr
}

func (f *fakeDarwinNotifyClient) OnNotificationResponse(cb func(notifications.NotificationResult)) {
	f.cb = cb
}

func resetDarwinNotifyForTest(t *testing.T, client darwinNotificationClient, osaFn func(context.Context, string, string) error) {
	t.Helper()
	origClient := macNotifyClient
	origOSA := macNotifyOSAFn
	macNotifyMu.Lock()
	macNotifyClient = client
	macNotifyStarted = false
	macNotifyReady = false
	macNotifyOSAFn = osaFn
	macNotifyMu.Unlock()
	t.Cleanup(func() {
		macNotifyMu.Lock()
		macNotifyClient = origClient
		macNotifyStarted = false
		macNotifyReady = false
		macNotifyOSAFn = origOSA
		macNotifyMu.Unlock()
	})
}

func TestDarwinShowSystemToastUsesNativeUserNotifications(t *testing.T) {
	fake := &fakeDarwinNotifyClient{authCheck: false, authReq: true}
	osaCalled := false
	resetDarwinNotifyForTest(t, fake, func(_ context.Context, _, _ string) error {
		osaCalled = true
		return nil
	})

	target := events.OpenMailIntent{ProfileID: "personal", AccountID: "acc-1", MailID: "mail-9"}
	err := showSystemToast(context.Background(), toastMessage{
		title:  "新邮件 · Alice",
		body:   "测试主题",
		target: target,
	})
	if err != nil {
		t.Fatalf("原生通知应发送成功，实际失败: %v", err)
	}
	if osaCalled {
		t.Fatal("原生通知可用时不应回退到 osascript")
	}
	if len(fake.sent) != 1 {
		t.Fatalf("预期发送 1 条通知，实际 %d 条", len(fake.sent))
	}
	got := fake.sent[0]
	if got.ID == "" || got.Title != "新邮件 · Alice" || got.Body != "测试主题" {
		t.Fatalf("通知基础字段不符: %+v", got)
	}
	intent := launchIntentFromMacUserInfo(got.Data)
	if intent.OpenMail == nil || *intent.OpenMail != target || intent.WakeOnly {
		t.Fatalf("点击通知跳转意图还原不符: %+v", intent)
	}
}

func TestDarwinShowSystemToastDeniedReturnsGuidance(t *testing.T) {
	fake := &fakeDarwinNotifyClient{authCheck: false, authReq: false}
	resetDarwinNotifyForTest(t, fake, func(_ context.Context, _, _ string) error {
		t.Fatal("权限被拒时不应静默回退 osascript")
		return nil
	})

	err := showSystemToast(context.Background(), toastMessage{title: "测试", body: "正文"})
	if err == nil || !strings.Contains(err.Error(), "系统设置 → 通知 → OmniMail") {
		t.Fatalf("未返回预期权限引导提示: %v", err)
	}
	if len(fake.sent) != 0 {
		t.Fatal("未获授权时不应投递通知")
	}
}

func TestDarwinShowSystemToastFallsBackToOSAOutsideAppBundle(t *testing.T) {
	fake := &fakeDarwinNotifyClient{startupErr: errors.New("notifications require a valid bundle identifier")}
	var gotTitle, gotBody string
	resetDarwinNotifyForTest(t, fake, func(_ context.Context, title, body string) error {
		gotTitle, gotBody = title, body
		return nil
	})

	if err := showSystemToast(context.Background(), toastMessage{title: "  ", body: "测试内容"}); err != nil {
		t.Fatalf("非 Bundle 环境回退 osascript 失败: %v", err)
	}
	if gotTitle != "OmniMail" || gotBody != "测试内容" {
		t.Fatalf("回退参数不符: title=%q body=%q", gotTitle, gotBody)
	}
}

func TestLaunchIntentFromMacUserInfoInvalidFallsBackToWakeOnly(t *testing.T) {
	if got := launchIntentFromMacUserInfo(nil); !got.WakeOnly || got.OpenMail != nil {
		t.Fatalf("空载荷应回退 WakeOnly: %+v", got)
	}
	if got := launchIntentFromMacUserInfo(map[string]any{"profileId": "personal"}); !got.WakeOnly || got.OpenMail != nil {
		t.Fatalf("不完整载荷应回退 WakeOnly: %+v", got)
	}
}
