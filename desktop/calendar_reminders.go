package main

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

type calendarReminderHook struct {
	done chan struct{}
}

func (h *calendarReminderHook) OnSessionOpened(sess *profilemgr.Session) {
	h.done = make(chan struct{})
	done := h.done
	go func() {
		defer close(done)
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			processCalendarReminders(sess)
			select {
			case <-sess.Ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (h *calendarReminderHook) OnSessionClosing(_ *profilemgr.Session) {
	if h.done != nil {
		<-h.done
		h.done = nil
	}
}

func (*calendarReminderHook) OnSettingsChanged(*profilemgr.Session, config.AppSettings) {}

func processCalendarReminders(sess *profilemgr.Session) {
	if sess.Ctx.Err() != nil {
		return
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if !settings.CalendarReminders || !settings.ShowDesktopNotifications || settings.NotificationPermission != "granted" {
		return
	}
	n, err := claimCalendarReminders(sess.Ctx, sess.DB, time.Now())
	if err != nil || n == 0 || sess.Ctx.Err() != nil {
		return
	}
	title, body := "OmniMail 日程提醒", "未来 10 分钟内有日程。打开 OmniMail 查看详情。"
	if settings.Language == "en-US" {
		title, body = "OmniMail calendar reminder", "An event starts in the next 10 minutes. Open OmniMail for details."
	}
	// 系统锁屏通知只显示通用提示，不暴露邮件、组织者或会议标题。
	ctx, cancel := context.WithTimeout(sess.Ctx, 3*time.Second)
	defer cancel()
	_ = showPrivacySystemToast(ctx, title, body)
}

func claimCalendarReminders(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	res, err := db.ExecContext(ctx, `UPDATE calendar_events SET reminded_at=?
		WHERE reminded_at=0 AND start_at>? AND start_at<=? AND is_all_day=0 AND method!='CANCEL'
		  AND rsvp_status IN ('organizer','accepted','tentative')
		  AND NOT EXISTS (SELECT 1 FROM outbox_jobs
		    WHERE message_id=calendar_events.message_id AND state!='sent')`,
		now.UnixMilli(), now.UnixMilli(), now.Add(10*time.Minute).UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
