package mailproto_test

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/mailproto"
)

func TestICSCalendarTime(t *testing.T) {
	for _, tc := range []struct {
		name, fields, timezone string
		start, end             time.Time
		allDay, invalid        bool
	}{
		{"Outlook", "DTSTART;TZID=China Standard Time:20261208T090000\r\nDTEND;TZID=China Standard Time:20261208T100000",
			"Asia/Shanghai", time.Date(2026, 12, 8, 1, 0, 0, 0, time.UTC), time.Date(2026, 12, 8, 2, 0, 0, 0, time.UTC), false, false},
		{"全天", "DTSTART;VALUE=DATE:20261208", "UTC",
			time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC), true, false},
		{"无效日期", "DTSTART:20260230T090000Z", "", time.Time{}, time.Time{}, false, true},
		{"未知时区", "DTSTART;TZID=Unknown:20261208T090000", "", time.Time{}, time.Time{}, false, true},
		{"无效结束", "DTSTART:20261208T090000Z\r\nDTEND:wrong", "", time.Time{}, time.Time{}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nMETHOD:REQUEST\r\nBEGIN:VEVENT\r\nUID:test\r\n" + tc.fields + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
			inv, err := mailproto.ParseICSInvite(raw, "", "", "")
			if tc.invalid {
				if err == nil || inv != nil {
					t.Fatal("无效时间不应生成日程")
				}
				return
			}
			if err != nil || inv == nil || inv.Timezone != tc.timezone || inv.IsAllDay != tc.allDay ||
				inv.StartAtMs != tc.start.UnixMilli() || inv.EndAtMs != tc.end.UnixMilli() {
				t.Fatalf("时间解析不符：%+v (%v)", inv, err)
			}
		})
	}
}

func TestICSRequestReplyRoundTrip(t *testing.T) {
	start := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	in := mailproto.ComposeCalendarInput{
		Title: strings.Repeat("邀请", 35), Description: "第一行\r\n第二行;含分号",
		Location: "会议室, 101", MeetingLink: "https://example.com/meeting",
		StartAtMs: start.UnixMilli(), EndAtMs: start.AddDate(0, 0, 2).UnixMilli(), IsAllDay: true,
	}
	raw, inv, err := mailproto.BuildICSRequestPayload(in, `Organizer, "A"`, "o@example.com",
		[]string{"a@example.com"}, []string{"b@example.com", "A@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"METHOD:REQUEST", "ROLE=REQ-PARTICIPANT", "ROLE=OPT-PARTICIPANT", "PARTSTAT=NEEDS-ACTION", "RSVP=TRUE", "DTEND;VALUE=DATE:20261210"} {
		if !strings.Contains(raw, part) {
			t.Fatalf("请求缺少 %s", part)
		}
	}
	if inv.Title != in.Title || inv.Description != "第一行\n第二行;含分号" ||
		inv.LocationText != in.Location || len(inv.Attendees) != 3 || inv.RSVP != "organizer" {
		t.Fatalf("生成邀请字段不符：%+v", inv)
	}
	reply := mailproto.BuildICSReplyPayload(inv, "Guest", "a@example.com", "tentative")
	parsed, err := mailproto.ParseICSInvite(reply, "", "", "")
	if err != nil || parsed == nil || !parsed.IsAllDay || parsed.UID != inv.UID ||
		parsed.Method != "REPLY" || parsed.Attendees[1].Status != "tentative" {
		t.Fatalf("回执解析不符：%+v (%v)", parsed, err)
	}
	in.MeetingLink = "javascript:alert(1)"
	if _, _, err := mailproto.BuildICSRequestPayload(in, "", "o@example.com", []string{"a@example.com"}, nil); err == nil {
		t.Fatal("不应接受非 HTTP(S) 会议链接")
	}
}

func TestCalendarDoesNotUseUnrelatedMessageLinks(t *testing.T) {
	const raw = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:test\r\nDTSTART:20261208T140000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	invite, err := mailproto.ParseICSInvite(raw, "", "", "https://example.test/zoom.us https://zoom.us.attacker.test/link")
	if err != nil || invite == nil || invite.MeetingLink != "" {
		t.Fatalf("不应把仅出现在正文的普通链接当成入会入口：%+v (%v)", invite, err)
	}
}
