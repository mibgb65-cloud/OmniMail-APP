package mailproto

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/emersion/go-ical"
	"github.com/teambition/rrule-go"
)

// InviteSchedule 以民用日期表示全天截止日，实际展开使用原始规则和事件时区。
type InviteSchedule struct {
	Rule            string  `json:"rule,omitempty"`
	Frequency       string  `json:"frequency,omitempty"`
	Interval        int     `json:"interval,omitempty"`
	Count           int     `json:"count,omitempty"`
	Until           string  `json:"until,omitempty"`
	Excluded        []int64 `json:"excluded,omitempty"`
	Added           []int64 `json:"added,omitempty"`
	ReminderMinutes int     `json:"reminderMinutes,omitempty"`
}

func (s *InviteSchedule) JSON() string {
	if s == nil {
		return ""
	}
	data, _ := json.Marshal(s)
	return string(data)
}

func DecodeSchedule(raw string) *InviteSchedule {
	var s InviteSchedule
	if raw == "" || json.Unmarshal([]byte(raw), &s) != nil {
		return nil
	}
	return &s
}

func parseInviteSchedule(ev ical.Event, start time.Time, allDay bool) *InviteSchedule {
	s := &InviteSchedule{ReminderMinutes: displayReminder(ev)}
	if p := ev.Props.Get(ical.PropRecurrenceRule); p != nil {
		raw := strings.ToUpper(strings.TrimSpace(p.Value))
		if rule := inviteRule(raw, start); rule != nil {
			o := rule.OrigOptions
			s.Rule, s.Frequency = raw, o.Freq.String()
			s.Interval, s.Count = max(1, o.Interval), o.Count
			if !o.Until.IsZero() {
				until := o.Until.In(start.Location())
				if allDay {
					until = o.Until.UTC()
				}
				s.Until = until.Format(time.DateOnly)
			}
			s.Excluded = scheduleDates(ev, ical.PropExceptionDates, start.Location())
			s.Added = scheduleDates(ev, ical.PropRecurrenceDates, start.Location())
		}
	}
	if s.Rule == "" && s.ReminderMinutes == 0 {
		return nil
	}
	return s
}

func scheduleDates(ev ical.Event, name string, loc *time.Location) []int64 {
	var dates []int64
	for _, p := range ev.Props.Values(name) {
		for value := range strings.SplitSeq(p.Value, ",") {
			p.Value = value
			if at, err := p.DateTime(loc); err == nil && !at.IsZero() {
				dates = append(dates, at.UnixMilli())
			}
			if len(dates) == 512 {
				return dates
			}
		}
	}
	return dates
}

// 限制为日级及以上的规则，避免外部邮件按秒或通过时间字段组合生成大量实例。
func inviteRule(raw string, start time.Time) *rrule.RRule {
	if len(raw) == 0 || len(raw) > 1024 || strings.ContainsAny(raw, "\r\n\x00") {
		return nil
	}
	seen := map[string]bool{}
	for field := range strings.SplitSeq(raw, ";") {
		name, _, _ := strings.Cut(field, "=")
		switch name {
		case "FREQ", "INTERVAL", "COUNT", "UNTIL", "WKST", "BYDAY", "BYMONTHDAY", "BYMONTH", "BYSETPOS":
		default:
			return nil
		}
		if seen[name] {
			return nil
		}
		seen[name] = true
	}
	o, err := rrule.StrToROptionInLocation(raw, start.Location())
	if err != nil || o.Freq > rrule.DAILY || o.Interval > 366 || (seen["INTERVAL"] && o.Interval < 1) ||
		(seen["COUNT"] && (o.Count < 1 || seen["UNTIL"])) || (!o.Until.IsZero() && o.Until.Before(start)) {
		return nil
	}
	o.Dtstart = start
	rule, err := rrule.NewRRule(*o)
	if err != nil {
		return nil
	}
	return rule
}

// 只接受相对开始时间的 DISPLAY，忽略可执行动作、邮件动作和超长提前量。
func displayReminder(ev ical.Event) int {
	for _, child := range ev.Children {
		if child.Name != ical.CompAlarm || !strings.EqualFold(propText(child.Props, ical.PropAction), "DISPLAY") {
			continue
		}
		p := child.Props.Get(ical.PropTrigger)
		if p == nil || len(p.Value) > 20 || !strings.HasPrefix(p.Value, "-P") {
			continue
		}
		if rel := p.Params.Get("RELATED"); rel != "" && !strings.EqualFold(rel, "START") {
			continue
		}
		if d, err := p.Duration(); err == nil && d <= -time.Minute && d >= -30*24*time.Hour && d%time.Minute == 0 {
			return int(-d / time.Minute)
		}
	}
	return 0
}
