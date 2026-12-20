package main

import (
	"testing"
	"time"

	"omnimail/internal/storage"
)

func TestCalendarRemindersClaimOnce(t *testing.T) {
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
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	start := now.Add(10 * time.Minute).UnixMilli()
	if _, err := db.Exec(`INSERT INTO calendar_events(uid,account_id,start_at,end_at,method,rsvp_status,is_all_day,completed_at) VALUES
		('event','a',?1,?2,'REQUEST','accepted',0,0), ('cancel','a',?1,?2,'CANCEL','accepted',0,0),
		('pending','a',?1,?2,'REQUEST','pending',0,0), ('all-day','a',?1,?2,'PUBLISH','accepted',1,0),
		('done','a',?1,?2,'REQUEST','accepted',0,?3)`,
		start, start+time.Hour.Milliseconds(), now.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{1, 0} {
		n, err := claimCalendarReminders(t.Context(), db, now)
		if err != nil || n != want {
			t.Fatalf("应抢占 %d 条提醒，实际 %d (%v)", want, n, err)
		}
	}
	// 恢复已完成日程后，仍按原规则在到期窗口内提醒一次。
	if _, err := db.Exec(`UPDATE calendar_events SET completed_at=0 WHERE uid='done'`); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{1, 0} {
		n, err := claimCalendarReminders(t.Context(), db, now)
		if err != nil || n != want {
			t.Fatalf("恢复后应抢占 %d 条提醒，实际 %d (%v)", want, n, err)
		}
	}
}
