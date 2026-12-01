package main

import (
	"context"
	"fmt"
	"time"

	"omnimail/internal/events"
	"omnimail/services"
)

func (q *SystemToastQueue) NotifyIncoming(ev services.NotifyMailEvent) {
	if ev.Otp == nil {
		q.EnqueueMail(ev)
		return
	}
	q.NotifyOtpNow(ev)
}

func (q *SystemToastQueue) NotifyOtpNow(ev services.NotifyMailEvent) {
	if ev.Otp == nil || q.ctx.Err() != nil || time.Now().UnixMilli() >= ev.Otp.ExpiresAtUnixMs {
		return
	}
	ctx := q.ctx
	if ev.SessionContext != nil {
		if ev.SessionContext.Err() != nil {
			return
		}
		merged, cancel := context.WithCancel(q.ctx)
		stop := context.AfterFunc(ev.SessionContext, cancel)
		defer stop()
		defer cancel()
		ctx = merged
	}
	title, body := formatOtpToast(ev)
	target := events.OpenMailIntent{ProfileID: ev.ProfileID, AccountID: ev.AccountID, MailID: ev.MailID}
	_ = q.send(ctx, toastMessage{limitToastText(title, 120), limitToastText(body, 240), target})
}

func formatOtpToast(ev services.NotifyMailEvent) (string, string) {
	if !ev.ShowOtpCode {
		// 发件人和主题也可能包含验证码，隐藏时不使用任何来自邮件的文字。
		return "收到新的登录验证码", "已隐藏验证码明文 · 打开 OmniMail 一键复制"
	}
	title := "验证码：" + ev.Otp.Code
	if ev.Otp.Issuer != "" {
		title = "[" + ev.Otp.Issuer + "] " + title
	}
	if ev.AutoCopied {
		return title, "已自动复制到剪贴板，可直接粘贴"
	}
	if ev.Otp.ExpiresMinutes > 0 {
		return title, fmt.Sprintf("邮件注明 %d 分钟内有效 · 回到 OmniMail 一键复制", ev.Otp.ExpiresMinutes)
	}
	return title, "回到 OmniMail 一键复制"
}
