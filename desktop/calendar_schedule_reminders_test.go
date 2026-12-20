package main

import (
	"testing"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestRepeatedAllDayReminderUsesLocalMidnight(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
		imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
		'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	schedule := &mailproto.InviteSchedule{Rule: "FREQ=DAILY;UNTIL=20261219T000000;INTERVAL=1;WKST=SU", ReminderMinutes: 1080}
	for _, status := range []string{"accepted", "tentative", "declined", "pending", "cancel"} {
		method := "REQUEST"
		if status == "cancel" {
			method = "CANCEL"
		}
		_, err := db.Exec(`INSERT INTO calendar_events(uid, account_id, start_at,end_at,is_all_day,timezone,rsvp_status,method,schedule_json)
			VALUES(?, 'a',?,?,1,'UTC',?,?,?)`, status, start.UnixMilli(), start.AddDate(0, 0, 1).UnixMilli(), status, method, schedule.JSON())
		if err != nil {
			t.Fatal(err)
		}
	}
	first := time.Date(2026, 12, 17, 6, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	for _, tc := range []struct {
		at   time.Time
		want int64
	}{
		{first.Add(-time.Second), 0}, {first, 2}, {first, 0}, {first.Add(time.Hour), 0},
		{first.AddDate(0, 0, 1), 2}, {first.AddDate(0, 0, 1), 0}, {first.AddDate(0, 0, 2), 0},
	} {
		n, err := claimCalendarReminders(t.Context(), db, tc.at)
		if err != nil || n != tc.want {
			t.Fatalf("%v 期望 %d 条提醒，实际 %d (%v)", tc.at, tc.want, n, err)
		}
	}
}

func TestRepeatedCompletedReminderSkipsUntilRestored(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
		imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
		'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	schedule := &mailproto.InviteSchedule{Rule: "FREQ=DAILY;UNTIL=20261219T000000;INTERVAL=1;WKST=SU", ReminderMinutes: 1080}
	if _, err := db.Exec(`INSERT INTO calendar_events(uid, account_id, start_at,end_at,is_all_day,timezone,rsvp_status,method,schedule_json,completed_at)
		VALUES('done', 'a',?,?,1,'UTC','accepted','REQUEST',?,?)`, start.UnixMilli(), start.AddDate(0, 0, 1).UnixMilli(), schedule.JSON(), start.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	first := time.Date(2026, 12, 17, 6, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	if n, err := claimCalendarReminders(t.Context(), db, first); err != nil || n != 0 {
		t.Fatalf("已完成重复日程不应提醒，实际 %d (%v)", n, err)
	}
	if _, err := db.Exec(`UPDATE calendar_events SET completed_at=0 WHERE uid='done'`); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{1, 0} {
		n, err := claimCalendarReminders(t.Context(), db, first)
		if err != nil || n != want {
			t.Fatalf("恢复后应抢占 %d 条提醒，实际 %d (%v)", want, n, err)
		}
	}
}
