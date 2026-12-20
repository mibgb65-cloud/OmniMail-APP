package mailproto_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"omnimail/internal/mailproto"
)

func calendarSample(fields string) (*mailproto.ParsedMeetingInvite, error) {
	return mailproto.ParseICSInvite(strings.Join([]string{"BEGIN:VCALENDAR", "VERSION:2.0", "BEGIN:VEVENT", "UID:series", fields, "END:VEVENT", "END:VCALENDAR", ""}, "\r\n"), "", "", "")
}

func TestAllDayDateBoundaries(t *testing.T) {
	const start = "DTSTART;VALUE=DATE:20261218\r\n"
	for _, tc := range []struct {
		fields string
		days   int
	}{
		{start + "DTEND;VALUE=DATE:20261218", 1},
		{start + "DTEND;VALUE=DATE:20261219", 1},
		{start + "DTEND;VALUE=DATE:20261220", 2},
		{start + "DTEND;VALUE=DATE:20261217", 0},
		{start + "DTEND:20261218T000000Z", 0},
		{start + "DURATION:PT0S", 0},
		{"DTSTART:20261218T080000Z\r\nDTEND:20261218T080000Z", 0},
	} {
		inv, err := calendarSample(tc.fields)
		if tc.days == 0 {
			if err == nil || inv != nil {
				t.Errorf("错误接受无效时间 %q", tc.fields)
			}
			continue
		}
		if err != nil || inv == nil || !inv.IsAllDay || inv.EndAtMs-inv.StartAtMs != int64(tc.days)*86400000 {
			t.Errorf("日期边界未按预期解析 %q (%v)", tc.fields, err)
		}
	}
}

func TestInviteScheduleDates(t *testing.T) {
	const date = "DTSTART;VALUE=DATE:20261218\r\n"
	for _, tc := range []struct {
		fields string
		days   []int
	}{
		{"RRULE:FREQ=DAILY;UNTIL=20261219", []int{18, 19}},
		{"RRULE:FREQ=DAILY;INTERVAL=2;COUNT=3", []int{18, 20, 22}},
		{"RRULE:FREQ=WEEKLY;COUNT=2;BYDAY=FR", []int{18, 25}},
		{"RRULE:FREQ=DAILY;COUNT=4\r\nEXDATE;VALUE=DATE:20261219,20261220\r\nRDATE;VALUE=DATE:20261225", []int{18, 21, 25}},
		{"RRULE:FREQ=DAILY", []int{18, 19, 20, 21}},
		{"RRULE:FREQ=SECONDLY;COUNT=999999", []int{18}},
		{"RRULE:FREQ=DAILY;INTERVAL=0", []int{18}},
		{"RRULE:FREQ=DAILY;COUNT=-1", []int{18}},
	} {
		inv, err := calendarSample(date + tc.fields)
		if err != nil || inv == nil {
			t.Fatal("无效重复规则应保留邀请", err)
		}
		var got []int
		for _, ms := range inv.Schedule.Starts(inv.StartAtMs, inv.Timezone, inv.StartAtMs, inv.StartAtMs+10*86400000, 4) {
			got = append(got, time.UnixMilli(ms).UTC().Day())
		}
		if !slices.Equal(got, tc.days) {
			t.Errorf("%s: %v", tc.fields, got)
		}
	}
}

func TestInviteIgnoresOtherAlarmTypes(t *testing.T) {
	for _, alarm := range []string{"ACTION:EMAIL\r\nTRIGGER:-PT18H", "ACTION:DISPLAY\r\nTRIGGER;RELATED=END:-PT10M", "ACTION:DISPLAY\r\nTRIGGER:PT18H"} {
		inv, err := calendarSample("DTSTART;VALUE=DATE:20261218\r\nBEGIN:VALARM\r\n" + alarm + "\r\nEND:VALARM")
		if err != nil || inv == nil || inv.Schedule != nil {
			t.Errorf("意外采用提醒 %s (%v)", alarm, err)
		}
	}
}
