package mailproto

import (
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/emersion/go-ical"
)

// BuildICSExportPayload 在没有原始 MIME（例如 JMAP）时重建邀请，不凭空生成回执或身份。
func BuildICSExportPayload(inv ParsedMeetingInvite) (string, error) {
	if inv.UID == "" {
		return "", fmt.Errorf("该邮件不包含可导出的日程")
	}
	var start, end time.Time
	if inv.EndAtMs > inv.StartAtMs {
		start, end = time.UnixMilli(inv.StartAtMs), time.UnixMilli(inv.EndAtMs)
	}
	method := inv.Method
	if method == "" {
		method = "PUBLISH"
	}
	cal, ev := newCalendarEvent(method, inv.UID, inv.Sequence, inv.Title, start, end, inv.IsAllDay)
	if org, err := calendarMailbox(inv.OrganizerEmail); err == nil {
		ev.Props.Set(calendarAddress(ical.PropOrganizer, inv.OrganizerName, org))
	}
	for key, value := range map[string]string{ical.PropLocation: inv.LocationText, ical.PropDescription: inv.Description} {
		if value != "" {
			ev.Props.SetText(key, strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n"))
		}
	}
	for _, attendee := range inv.Attendees {
		if addr, err := calendarMailbox(attendee.Email); err == nil && attendee.Status != "organizer" {
			p := calendarAddress(ical.PropAttendee, attendee.Name, addr)
			partStat := map[string]string{"accepted": "ACCEPTED", "tentative": "TENTATIVE", "declined": "DECLINED"}[attendee.Status]
			if partStat == "" {
				partStat = "NEEDS-ACTION"
			}
			p.Params.Set("PARTSTAT", partStat)
			ev.Props.Add(p)
		}
	}
	if inv.MeetingLink != "" {
		if u, err := url.Parse(inv.MeetingLink); err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https") {
			p := ical.NewProp(ical.PropURL)
			p.Value = u.String()
			ev.Props.Set(p)
		}
	}
	return encodeCalendar(cal)
}

func calendarAddress(prop, name, email string) *ical.Prop {
	p := ical.NewProp(prop)
	p.Value = "mailto:" + strings.ReplaceAll(url.PathEscape(email), "?", "%3F")
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '"' {
			return ' '
		}
		return r
	}, name)
	if name = strings.TrimSpace(name); name != "" && len(name) <= 512 {
		p.Params.Set(ical.ParamCommonName, name)
	}
	return p
}

func encodeCalendar(cal *ical.Calendar) (string, error) {
	var raw, folded strings.Builder
	if err := ical.NewEncoder(&raw).Encode(cal); err != nil {
		return "", err
	}
	// RFC 5545 按字节折行，且保留 UTF-8 字符边界。
	for line := range strings.SplitSeq(strings.TrimSuffix(raw.String(), "\r\n"), "\r\n") {
		limit := 75
		for len(line) > limit {
			n := limit
			for !utf8.RuneStart(line[n]) {
				n--
			}
			folded.WriteString(line[:n] + "\r\n ")
			line = line[n:]
			limit = 74
		}
		folded.WriteString(line + "\r\n")
	}
	return folded.String(), nil
}

func BuildICSReplyPayload(inv ParsedMeetingInvite, attendeeName, attendeeEmail, rsvp string) string {
	partStat := map[string]string{"accepted": "ACCEPTED", "tentative": "TENTATIVE", "declined": "DECLINED"}[rsvp]
	addr, aErr := calendarMailbox(attendeeEmail)
	org, oErr := calendarMailbox(inv.OrganizerEmail)
	if aErr != nil || oErr != nil || partStat == "" || inv.UID == "" || inv.EndAtMs <= inv.StartAtMs {
		return ""
	}
	cal, ev := newCalendarEvent("REPLY", inv.UID, inv.Sequence, inv.Title,
		time.UnixMilli(inv.StartAtMs), time.UnixMilli(inv.EndAtMs), inv.IsAllDay)
	ev.Props.Set(calendarAddress(ical.PropOrganizer, inv.OrganizerName, org))
	p := calendarAddress(ical.PropAttendee, attendeeName, addr)
	p.Params.Set("PARTSTAT", partStat)
	ev.Props.Set(p)
	raw, _ := encodeCalendar(cal)
	return raw
}
