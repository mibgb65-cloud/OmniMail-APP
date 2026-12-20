package main

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/services"
)

type calendarReminderHook struct {
	done chan struct{}
	bus  *events.Bus
}

func (h *calendarReminderHook) OnSessionOpened(sess *profilemgr.Session) {
	h.done = make(chan struct{})
	done := h.done
	repaired := make(chan struct{})
	go func() {
		defer close(repaired)
		services.RepairCalendarInvites(sess, h.bus)
	}()
	go func() {
		defer close(done)
		defer func() { <-repaired }()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			processReplyReminders(sess, h.bus)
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
	title, body := "OmniMail 日程提醒", "打开 OmniMail 查看日程。"
	if settings.Language == "en-US" {
		title, body = "OmniMail calendar reminder", "Open OmniMail to view your event."
	}
	// 系统锁屏通知只显示通用提示，不暴露邮件、组织者或会议标题。
	ctx, cancel := context.WithTimeout(sess.Ctx, 3*time.Second)
	defer cancel()
	_ = showPrivacySystemToast(ctx, title, body)
}

func claimCalendarReminders(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE calendar_events SET reminded_at=?
		WHERE schedule_json='' AND reminded_at=0 AND completed_at=0 AND start_at>? AND start_at<=? AND is_all_day=0 AND method!='CANCEL'
		  AND rsvp_status IN ('organizer','accepted','tentative')
		  AND NOT EXISTS (SELECT 1 FROM outbox_jobs
		    WHERE message_id=calendar_events.message_id AND state!='sent')`,
		now.UnixMilli(), now.UnixMilli(), now.Add(10*time.Minute).UnixMilli())
	if err != nil {
		return 0, err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	extra, err := claimScheduledReminders(ctx, tx, now)
	if err != nil {
		return 0, err
	}
	return count + extra, tx.Commit()
}
