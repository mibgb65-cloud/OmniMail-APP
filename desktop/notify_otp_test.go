package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"omnimail/internal/otp"
	"omnimail/services"
)

func TestOtpToastBypassesBatchWindowAndHidesCode(t *testing.T) {
	toasts := make(chan toastMessage, 1)
	q := newSystemToastQueue(time.Hour, func(_ context.Context, m toastMessage) error {
		toasts <- m
		return nil
	})
	defer q.Stop()
	q.NotifyIncoming(services.NotifyMailEvent{
		ProfileID: "p", MailID: "m", AccountID: "a", Sender: "482910", Subject: "482910",
		Otp: &otp.MailOtpDTO{Code: "482910", Issuer: "482910", ExpiresAtUnixMs: time.Now().Add(time.Minute).UnixMilli()},
	})
	select {
	case m := <-toasts:
		if strings.Contains(m.title+m.body, "482910") || m.target.MailID != "m" {
			t.Fatal("通知泄露了隐藏的验证码或丢失跳转目标")
		}
	default:
		t.Fatal("验证码通知不得等待合并窗口")
	}
}

func TestNotificationScriptEscapesUntrustedText(t *testing.T) {
	if got := appleScriptLiteral("x\"\n\\y"); got != `"x\" \\y"` {
		t.Fatal("通知正文未按 AppleScript 字符串字面量转义")
	}
}
