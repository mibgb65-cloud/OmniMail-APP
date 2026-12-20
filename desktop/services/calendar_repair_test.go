package services

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
	"omnimail/internal/storage"
	"omnimail/internal/syncer"
)

func TestInlineInviteFromIngestAndCache(t *testing.T) {
	mgr := profilemgr.NewManager(&aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}, nil)
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	put := func(stmt string, args ...any) {
		t.Helper()
		if _, err := sess.DB.Exec(stmt, args...); err != nil {
			t.Fatal(err)
		}
	}
	put(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,
		smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','me@example.test','imap','IMAP','password',
		'example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`)
	raw := strings.Join([]string{
		"From: host@example.test", "To: me@example.test", "Message-ID: <day@example.test>", "Subject: Test", "MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=alt", "", "--alt", "Content-Type: text/plain", "", "Body", "--alt",
		"Content-Type: text/calendar; method=REQUEST", "Content-Transfer-Encoding: 8Bit", "",
		"BEGIN:VCALENDAR", "METHOD:REQUEST", "VERSION:2.0", "BEGIN:VEVENT", "UID:daily",
		"DTSTART;VALUE=DATE:20261218", "DTEND;VALUE=DATE:20261218", "STATUS:TENTATIVE",
		"RRULE:FREQ=DAILY;UNTIL=20261219T000000;INTERVAL=1;WKST=SU",
		"ORGANIZER:mailto:host@example.test", "ATTENDEE;RSVP=TRUE:mailto:me@example.test",
		"LOCATION:Room", "SUMMARY:Meeting", "BEGIN:VALARM", "TRIGGER:-PT18H", "ACTION:DISPLAY",
		"END:VALARM", "END:VEVENT", "END:VCALENDAR", "--alt--", "",
	}, "\r\n")
	pipeline := NewMailPipelineCoordinator(mgr, nil)
	id, created, err := syncer.IngestMessage(sess.DB, sess.Blobs, pipeline, syncer.IngestInput{
		Source: syncer.IngestSourceInitial, AccountID: "a", AccountEmail: "me@example.test", RemoteMailboxID: "inbox", RemoteUID: 1,
		Folder: "inbox", IsUnread: true, RawBytes: []byte(raw),
	})
	if err != nil || !created {
		t.Fatalf("收信失败: %v", err)
	}
	svc := NewMailService(mgr, nil, nil)
	day := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC).UnixMilli()
	const length = 86400000
	check := func(want string) {
		t.Helper()
		detail, err := svc.GetThreadDetail(id)
		inv := detail.MeetingInvite
		if err != nil || !detail.Unread || inv == nil || inv.RSVP != want || inv.LocationText != "Room" || inv.Schedule == nil || inv.Schedule.ReminderMinutes != 1080 {
			t.Fatalf("原邮件与邀请状态错误: %v", err)
		}
		page, err := svc.ListMessages(search.MailSearchQuery{Folder: "inbox"})
		if err != nil || len(page.Items) != 1 || page.Items[0].MeetingInvite == nil {
			t.Fatalf("列表漏掉邀请: %v", err)
		}
		for _, offset := range []int64{0, 1} {
			start := day + offset*length
			events, err := svc.ListCalendarEvents(t.Context(), start, start+length)
			if err != nil || len(events) != 1 || events[0].StartAtMs != start || events[0].EndAtMs != start+length || events[0].MessageID != id || events[0].RSVP != want {
				t.Fatalf("第 %d 天日程与原信不一致: %v", offset+1, err)
			}
		}
		all, err := svc.ListCalendarEvents(t.Context(), day, day+4*length)
		if err != nil || len(all) != 2 {
			t.Fatalf("截止日期后不应再重复: %v", err)
		}
	}
	check("pending")
	// 模拟旧版遗漏日程、升级、用户先于后台线程打开原信。
	put("DELETE FROM calendar_events")
	put("UPDATE messages SET meeting_invite_json=''")
	put("DELETE FROM schema_migrations WHERE version=32")
	if err := storage.RunMigrations(sess.DB); err != nil {
		t.Fatal(err)
	}
	check("pending")
	put("DELETE FROM calendar_events")
	put("UPDATE messages SET meeting_invite_json=''")
	put("INSERT INTO pending_invite_repairs VALUES(?)", id)
	RepairCalendarInvites(sess, nil)
	var stored string
	if err := sess.DB.QueryRow("SELECT meeting_invite_json FROM messages WHERE id=?", id).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	var invite mailproto.ParsedMeetingInvite
	if err := json.Unmarshal([]byte(stored), &invite); err != nil {
		t.Fatal(err)
	}
	invite.RSVP = "accepted"
	data, _ := json.Marshal(invite)
	tx, err := sess.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := persistCalendarResponse(tx, id, "a", invite, data); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	put("UPDATE calendar_events SET schedule_json=''")
	put("UPDATE messages SET meeting_invite_json=json_remove(meeting_invite_json,'$.schedule')")
	put("INSERT INTO pending_invite_repairs VALUES(?)", id)
	RepairCalendarInvites(sess, nil)
	RepairCalendarInvites(sess, nil)
	check("accepted")
	put(`INSERT INTO calendar_events(uid,account_id,title,start_at,end_at,is_all_day,method,rsvp_status) VALUES
		('later','a','Second',?,?,1,'REQUEST','accepted')`, day+length, day+2*length)
	mailproto.CheckCalendarConflict(sess.DB, "a", &invite)
	if invite.ConflictStatus != "conflict" || !strings.Contains(invite.ConflictHint, "2026-12-19") {
		t.Fatal("邀请应显示第二次发生时的冲突日期")
	}
	list, err := svc.ListCalendarEvents(t.Context(), day, day+3*length)
	if err != nil || len(list) != 3 || list[0].Conflict || !list[1].Conflict || !list[2].Conflict {
		t.Fatalf("只有第二天应冲突: %v", err)
	}
	put("UPDATE calendar_events SET method='CANCEL' WHERE uid='later'")
	mailproto.CheckCalendarConflict(sess.DB, "a", &invite)
	if invite.ConflictStatus != "free" {
		t.Fatal("已取消的重复时段应释放")
	}
	put("UPDATE calendar_events SET method='CANCEL',rsvp_status='declined' WHERE uid='daily'")
	put("INSERT INTO pending_invite_repairs VALUES(?)", id)
	RepairCalendarInvites(sess, nil)
	list, err = svc.ListCalendarEvents(t.Context(), day, day+3*length)
	if err != nil || len(list) != 3 || list[0].Method != "CANCEL" || list[1].Method != "CANCEL" {
		t.Fatalf("已取消的日程不能因历史修复恢复: %v", err)
	}
}
