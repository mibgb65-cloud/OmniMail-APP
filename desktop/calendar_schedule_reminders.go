package main

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/mailproto"
)

// 日历以 UTC 零点存放全天日期，提醒基准则是用户当前时区的当天零点。
func scheduleDue(schedule *mailproto.InviteSchedule, start int64, zone string, allDay bool, now time.Time, reminded int64) bool {
	if schedule == nil {
		return false
	}
	minutes := schedule.ReminderMinutes
	if minutes <= 0 || minutes > 30*24*60 {
		if allDay {
			return false
		}
		minutes = 10
	}
	lead := time.Duration(minutes) * time.Minute
	from, to := now, now.Add(lead)
	if allDay {
		from, to = now.Add(-24*time.Hour), to.Add(24*time.Hour)
	}
	for _, ms := range schedule.Starts(start, zone, from.UnixMilli(), to.UnixMilli()+1, 64) {
		at := time.UnixMilli(ms)
		if allDay {
			y, m, d := at.UTC().Date()
			at = time.Date(y, m, d, 0, 0, 0, 0, now.Location())
		}
		due := at.Add(-lead)
		if at.After(now) && !due.After(now) && reminded < due.UnixMilli() {
			return true
		}
	}
	return false
}

func claimScheduledReminders(ctx context.Context, tx *sql.Tx, now time.Time) (int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT uid,account_id,start_at,timezone,is_all_day,schedule_json,reminded_at
		FROM calendar_events WHERE schedule_json<>'' AND completed_at=0 AND method!='CANCEL' AND start_at<=?
		AND rsvp_status IN ('organizer','accepted','tentative')
		AND NOT EXISTS (SELECT 1 FROM outbox_jobs WHERE message_id=calendar_events.message_id AND state!='sent')`,
		now.Add(31*24*time.Hour).UnixMilli())
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type key struct{ uid, account string }
	var due []key
	for rows.Next() {
		var k key
		var start, reminded int64
		var zone, raw string
		var allDay bool
		if err := rows.Scan(&k.uid, &k.account, &start, &zone, &allDay, &raw, &reminded); err != nil {
			return 0, err
		}
		if scheduleDue(mailproto.DecodeSchedule(raw), start, zone, allDay, now, reminded) {
			due = append(due, k)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, k := range due {
		if _, err := tx.ExecContext(ctx, `UPDATE calendar_events SET reminded_at=? WHERE uid=? AND account_id=?`,
			now.UnixMilli(), k.uid, k.account); err != nil {
			return 0, err
		}
	}
	return int64(len(due)), nil
}
