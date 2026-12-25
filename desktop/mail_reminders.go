package main

import (
	"context"
	"fmt"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/followup"
	"omnimail/internal/profilemgr"
	"time"
)

func processReplyReminders(sess *profilemgr.Session, bus *events.Bus) {
	if bus == nil || sess.Ctx.Err() != nil {
		return
	}
	item, err := followup.Claim(sess.Ctx, sess.DB, time.Now())
	if err != nil || item.Count == 0 || sess.Ctx.Err() != nil {
		return
	}
	item.ProfileID = sess.Meta.ID
	bus.Emit(events.ReplyReminder, item)
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if !settings.ShowDesktopNotifications || settings.NotificationPermission != "granted" {
		return
	}
	title, body := "OmniMail 未回复提醒", "有一封邮件待回复，点击查看。"
	if settings.Language == "en-US" {
		title, body = "OmniMail reply reminder", "One email needs a reply. Click to open it."
	}
	if item.Count > 1 {
		body = fmt.Sprintf("%d 封邮件待回复，点击查看最早到期的邮件。", item.Count)
		if settings.Language == "en-US" {
			body = fmt.Sprintf("%d emails need a reply. Click to open the one due first.", item.Count)
		}
	}
	ctx, cancel := context.WithTimeout(sess.Ctx, 3*time.Second)
	defer cancel()
	_ = showSystemToast(ctx, toastMessage{title, body, events.OpenMailIntent{ProfileID: item.ProfileID, AccountID: item.AccountID, MailID: item.MailID}})
}

func notifyAutomation(sess *profilemgr.Session, account, mail, text string) {
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if !settings.ShowDesktopNotifications || settings.NotificationPermission != "granted" || sess.Ctx.Err() != nil {
		return
	}
	title := "OmniMail 自动化"
	if settings.Language == "en-US" {
		title = "OmniMail automation"
	}
	ctx, cancel := context.WithTimeout(sess.Ctx, 3*time.Second)
	defer cancel()
	_ = showSystemToast(ctx, toastMessage{title, text, events.OpenMailIntent{ProfileID: sess.Meta.ID, AccountID: account, MailID: mail}})
}
