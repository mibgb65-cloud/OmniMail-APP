package mailproto

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/emersion/go-ical"
)

type ComposeCalendarInput struct {
	Enabled     bool   `json:"enabled"`
	UID         string `json:"uid,omitempty"`
	Title       string `json:"title,omitempty"`
	StartAtMs   int64  `json:"startAtMs"`
	EndAtMs     int64  `json:"endAtMs"`
	IsAllDay    bool   `json:"isAllDay,omitempty"`
	Timezone    string `json:"timezone,omitempty"`
	Location    string `json:"location,omitempty"`
	MeetingLink string `json:"meetingLink,omitempty"`
	Description string `json:"description,omitempty"`
	Sequence    int    `json:"sequence,omitempty"`
}

func (in ComposeCalendarInput) Validate() error {
	for _, field := range []struct {
		text  string
		limit int
	}{{in.UID, 255}, {in.Title, 512}, {in.Location, 1024}, {in.Description, 16000}, {in.Timezone, 128}, {in.MeetingLink, 2048}} {
		if len(field.text) > field.limit || !utf8.ValidString(field.text) || strings.ContainsRune(field.text, 0) {
			return fmt.Errorf("日程字段格式无效或超出长度限制")
		}
	}
	if strings.ContainsAny(in.UID, "\r\n") || in.Sequence < 0 || int64(in.Sequence) > 1<<31-1 {
		return fmt.Errorf("日程标识或版本无效")
	}
	if in.Timezone != "" {
		if _, err := time.LoadLocation(calendarZone(in.Timezone)); err != nil {
			return fmt.Errorf("日程时区无效")
		}
	}
	if in.MeetingLink != "" {
		u, err := url.Parse(in.MeetingLink)
		if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return fmt.Errorf("会议链接须为有效的 HTTP 或 HTTPS 地址")
		}
	}
	return nil
}

func BuildICSRequestPayload(in ComposeCalendarInput, organizerName, organizerEmail string, to, cc []string) (string, ParsedMeetingInvite, error) {
	fail := func(err error) (string, ParsedMeetingInvite, error) { return "", ParsedMeetingInvite{}, err }
	if err := in.Validate(); err != nil {
		return fail(err)
	}
	if in.StartAtMs <= 0 || in.EndAtMs <= in.StartAtMs || in.EndAtMs >= 253402300800000 ||
		in.EndAtMs/1000 == in.StartAtMs/1000 {
		return fail(fmt.Errorf("日程结束时间必须晚于开始时间"))
	}
	if len(to)+len(cc) == 0 || len(to)+len(cc) > 500 {
		return fail(fmt.Errorf("会议邀请需有 1 至 500 位收件人或抄送人"))
	}
	org, err := calendarMailbox(organizerEmail)
	if err != nil {
		return fail(err)
	}
	if strings.TrimSpace(in.UID) == "" {
		in.UID = hex.EncodeToString(randBytes()) + "@omnimail.local"
	}
	start, end := time.UnixMilli(in.StartAtMs).UTC(), time.UnixMilli(in.EndAtMs).UTC()
	if in.IsAllDay && (!start.Equal(start.Truncate(24*time.Hour)) || !end.Equal(end.Truncate(24*time.Hour))) {
		return fail(fmt.Errorf("全天事件必须以完整日期为起止边界"))
	}
	cal, ev := newCalendarEvent("REQUEST", in.UID, strconv.Itoa(in.Sequence), in.Title, start, end, in.IsAllDay)
	ev.Props.Set(calendarAddress(ical.PropOrganizer, organizerName, org))
	for key, value := range map[string]string{ical.PropLocation: in.Location, ical.PropDescription: in.Description} {
		if value != "" {
			ev.Props.SetText(key, strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n"))
		}
	}
	if in.MeetingLink != "" {
		p := ical.NewProp(ical.PropURL)
		p.Value = in.MeetingLink
		ev.Props.Set(p)
	}
	seen := map[string]bool{strings.ToLower(org): true}
	for _, group := range []struct {
		role  string
		addrs []string
	}{{"REQ-PARTICIPANT", to}, {"OPT-PARTICIPANT", cc}} {
		for _, raw := range group.addrs {
			email, err := calendarMailbox(raw)
			if err != nil {
				return fail(err)
			}
			key := strings.ToLower(email)
			if seen[key] {
				continue
			}
			seen[key] = true
			p := calendarAddress(ical.PropAttendee, "", email)
			p.Params.Set("ROLE", group.role)
			p.Params.Set("PARTSTAT", "NEEDS-ACTION")
			p.Params.Set("RSVP", "TRUE")
			ev.Props.Add(p)
		}
	}
	if len(seen) == 1 {
		return fail(fmt.Errorf("会议邀请至少需要一位组织者以外的收件人"))
	}
	raw, err := encodeCalendar(cal)
	if err != nil {
		return fail(err)
	}
	inv, err := ParseICSInvite(raw, "", org, "")
	if err != nil || inv == nil {
		return fail(fmt.Errorf("无法生成会议邀请"))
	}
	if in.Timezone != "" && !in.IsAllDay {
		inv.Timezone = calendarZone(in.Timezone)
		loc, _ := time.LoadLocation(inv.Timezone)
		at := start.In(loc)
		inv.MonthLabel, inv.DayNumber = fmt.Sprintf("%d月", at.Month()), at.Format("02")
		inv.DateTimeText = calendarTimeText(at, end.In(loc), false)
	}
	return raw, *inv, nil
}

func randBytes() []byte {
	b := make([]byte, 16)
	rand.Read(b)
	return b
}

func calendarMailbox(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) <= 512 && strings.IndexFunc(raw, unicode.IsControl) < 0 {
		if addr, err := mail.ParseAddress(raw); err == nil && len(addr.Address) <= 254 &&
			!strings.ContainsAny(addr.Address, "\r\n\x00") {
			return addr.Address, nil
		}
	}
	return "", fmt.Errorf("会议参与者邮箱地址无效")
}

func newCalendarEvent(method, uid, seq, title string, start, end time.Time, allDay bool) (*ical.Calendar, *ical.Event) {
	cal, ev := ical.NewCalendar(), ical.NewEvent()
	if seq == "" {
		seq = "0"
	}
	cal.Props.SetText(ical.PropProductID, "-//OmniMail Desktop//Calendar 1.0//EN")
	cal.Props.SetText(ical.PropVersion, "2.0")
	cal.Props.SetText(ical.PropMethod, method)
	ev.Props.SetText(ical.PropUID, uid)
	ev.Props.SetText(ical.PropSequence, seq)
	ev.Props.SetText(ical.PropSummary, strings.Join(strings.Fields(title), " "))
	ev.Props.SetDateTime(ical.PropDateTimeStamp, time.Now().UTC())
	if !start.IsZero() && !end.IsZero() {
		if allDay {
			for key, at := range map[string]time.Time{ical.PropDateTimeStart: start, ical.PropDateTimeEnd: end} {
				p := ical.NewProp(key)
				p.SetDate(at.UTC())
				ev.Props.Set(p)
			}
		} else {
			ev.Props.SetDateTime(ical.PropDateTimeStart, start.UTC())
			ev.Props.SetDateTime(ical.PropDateTimeEnd, end.UTC())
		}
	}
	cal.Children = append(cal.Children, ev.Component)
	return cal, ev
}
