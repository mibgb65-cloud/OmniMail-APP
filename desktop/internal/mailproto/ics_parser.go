package mailproto

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/emersion/go-ical"
)

type CalendarAttendee struct {
	Name   string `json:"name"`
	Email  string `json:"email,omitempty"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

type ParsedMeetingInvite struct {
	Schedule         *InviteSchedule    `json:"schedule,omitempty"`
	UID              string             `json:"uid"`
	Method           string             `json:"method"`
	Sequence         string             `json:"sequence"`
	OrganizerEmail   string             `json:"organizerEmail"`
	OrganizerName    string             `json:"organizerName,omitempty"`
	Title            string             `json:"title"`
	MonthLabel       string             `json:"monthLabel"`
	DayNumber        string             `json:"dayNumber"`
	DateTimeText     string             `json:"dateTimeText"`
	PrevDateTimeText string             `json:"prevDateTimeText,omitempty"`
	LocationText     string             `json:"locationText"`
	MeetingLink      string             `json:"meetingLink"`
	ConflictStatus   string             `json:"conflictStatus"`
	ConflictHint     string             `json:"conflictHint,omitempty"`
	ICSFileName      string             `json:"icsFileName"`
	StartAtMs        int64              `json:"startAtMs"`
	EndAtMs          int64              `json:"endAtMs"`
	IsAllDay         bool               `json:"isAllDay,omitempty"`
	Timezone         string             `json:"timezone,omitempty"`
	Description      string             `json:"description,omitempty"`
	Attendees        []CalendarAttendee `json:"attendees"`
	RSVP             string             `json:"rsvp"`
}

var reMeetingURL = regexp.MustCompile(`https?://[^\s<>"')]+`)

const MaxCalendarICSBytes = 256 << 10

// ParseICSInvite 解析 RFC5545 VEVENT 并提取日程元数据与参会人状态。
func ParseICSInvite(rawICS, fileName, selfEmail, extraBody string) (*ParsedMeetingInvite, error) {
	if strings.TrimSpace(rawICS) == "" {
		return nil, nil
	}
	if len(rawICS) > MaxCalendarICSBytes {
		return nil, fmt.Errorf("日程邀请超过大小限制")
	}
	dec := ical.NewDecoder(strings.NewReader(strings.TrimPrefix(rawICS, "\ufeff")))
	cal, err := dec.Decode()
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(propText(cal.Props, ical.PropMethod))
	switch method {
	case "":
		method = "PUBLISH"
	case "REQUEST", "REPLY", "CANCEL", "PUBLISH":
	default:
		return nil, fmt.Errorf("不支持的日程邀请操作")
	}
	events := cal.Events()
	if len(events) == 0 {
		return nil, nil
	}
	ev := events[0]
	if ev.Props.Get(ical.PropRecurrenceID) != nil {
		return nil, fmt.Errorf("暂不支持修改重复日程中的单次安排")
	}
	uid := propText(ev.Props, ical.PropUID)
	if uid == "" || len(uid) > 255 || strings.ContainsAny(uid, "\r\n\x00") {
		return nil, fmt.Errorf("日程邀请缺少有效标识")
	}
	sequence := propText(ev.Props, ical.PropSequence)
	if sequence == "" {
		sequence = "0"
	}
	if n, err := strconv.ParseInt(sequence, 10, 32); err != nil || n < 0 {
		return nil, fmt.Errorf("无效的日程邀请版本")
	} else {
		sequence = strconv.FormatInt(n, 10)
	}
	summary := propText(ev.Props, ical.PropSummary)
	if summary == "" {
		summary = "日程会议邀请"
	}
	startT, endT, allDay, zone, err := parseEventTime(ev, method)
	if err != nil {
		return nil, err
	}

	loc := propText(ev.Props, ical.PropLocation)
	desc := propText(ev.Props, ical.PropDescription)
	link := extractMeetingURL(propText(ev.Props, ical.PropURL)+"\n"+loc+"\n"+desc, true)
	if link == "" {
		link = extractMeetingURL(extraBody[:min(len(extraBody), 32<<10)], false)
	}

	orgEmail, orgName, attendees, selfRSVP := parseAttendeesAndOrganizer(ev, selfEmail)
	if method == "CANCEL" {
		selfRSVP = "declined"
	}
	if fileName == "" {
		fileName = "invite.ics"
	}

	invite := &ParsedMeetingInvite{
		UID:            uid,
		Method:         method,
		Sequence:       sequence,
		OrganizerEmail: orgEmail,
		OrganizerName:  orgName,
		Title:          summary,
		LocationText:   loc,
		MeetingLink:    link,
		ConflictStatus: "free",
		ICSFileName:    fileName,
		IsAllDay:       allDay,
		Timezone:       zone,
		Description:    desc,
		Attendees:      attendees,
		RSVP:           selfRSVP,
	}
	if !startT.IsZero() {
		invite.Schedule = parseInviteSchedule(ev, startT, allDay)
		invite.StartAtMs, invite.EndAtMs = startT.UnixMilli(), endT.UnixMilli()
		invite.MonthLabel = fmt.Sprintf("%d月", int(startT.Month()))
		invite.DayNumber = fmt.Sprintf("%02d", startT.Day())
		invite.DateTimeText = calendarTimeText(startT, endT, allDay)
	}
	return invite, nil
}
