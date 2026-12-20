package mailproto_test

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/mailproto"
)

func TestInlineDailyAllDayInvite(t *testing.T) {
	raw := strings.Join([]string{
		"From: host@example.test", "To: guest@example.test", "MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=alt", "",
		"--alt", "Content-Type: text/html; charset=utf-8", "", "<p>通知</p>",
		"--alt", "Content-Type: text/calendar; method=REQUEST", "Content-Transfer-Encoding: 8Bit", "",
		"BEGIN:VCALENDAR", "METHOD:REQUEST", "VERSION:2.0", "BEGIN:VEVENT", "UID:daily",
		"DTSTART;VALUE=DATE:20261218", "DTEND;VALUE=DATE:20261218", "STATUS:TENTATIVE",
		"RRULE:FREQ=DAILY;UNTIL=20261219T000000;INTERVAL=1;WKST=SU",
		"ORGANIZER:mailto:host@example.test", "ATTENDEE;PARTSTAT=NEEDS-ACTION:mailto:guest@example.test",
		"LOCATION:会议室", "SUMMARY:会议", "BEGIN:VALARM", "TRIGGER:-PT18H", "ACTION:DISPLAY",
		"END:VALARM", "END:VEVENT", "END:VCALENDAR", "--alt--", "",
	}, "\r\n")
	mail, err := mailproto.ParseRawMessage([]byte(raw))
	if err != nil || mail.RawICS == "" || !strings.Contains(mail.BodyHTML, "通知") {
		t.Fatalf("正文和内联日历应同时保留: %v", err)
	}
	inv, err := mailproto.ParseICSInvite(mail.RawICS, mail.ICSFilename, "guest@example.test", "")
	if err != nil || inv == nil {
		t.Fatalf("缺少全天邀请卡: %v", err)
	}
	if !inv.IsAllDay || inv.EndAtMs-inv.StartAtMs != (24*time.Hour).Milliseconds() || inv.LocationText != "会议室" {
		t.Fatal("同日全天邀请应占一个自然日并保留地点")
	}
	if inv.Schedule == nil || inv.Schedule.Frequency != "DAILY" || inv.Schedule.Until != "2026-12-19" || inv.Schedule.ReminderMinutes != 1080 {
		t.Fatal("应保留每天重复、截止日期及提前 18 小时的显示提醒")
	}
	if inv.RSVP != "pending" || inv.Method != "REQUEST" || len(inv.Attendees) != 2 {
		t.Fatal("全天邀请应保留参会人和待确认状态")
	}
	exported, err := mailproto.BuildICSExportPayload(*inv)
	if err != nil {
		t.Fatal(err)
	}
	copy, err := mailproto.ParseICSInvite(exported, "", "guest@example.test", "")
	if err != nil || copy == nil || inv.Schedule.JSON() != copy.Schedule.JSON() || copy.EndAtMs != inv.EndAtMs {
		t.Fatalf("重复邀请导出再导入应保留重复和提醒: %v", err)
	}
	for _, status := range []string{"accepted", "tentative", "declined"} {
		reply := mailproto.BuildICSReplyPayload(*inv, "Guest", "guest@example.test", status)
		response, err := mailproto.ParseICSInvite(reply, "", "guest@example.test", "")
		if err != nil || response == nil || response.Method != "REPLY" || response.UID != inv.UID || response.RSVP != status || response.Schedule != nil || strings.Contains(reply, "RECURRENCE-ID") {
			t.Fatalf("系列回复状态错误：%s (%v)", status, err)
		}
	}
}
