package mailproto

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // Windows 等未安装 IANA 数据库的系统也需要正确处理会议时区。

	"github.com/emersion/go-ical"
)

var windowsCalendarZones = map[string]string{
	"china standard time": "Asia/Shanghai", "taipei standard time": "Asia/Taipei",
	"singapore standard time": "Asia/Singapore", "tokyo standard time": "Asia/Tokyo",
	"korea standard time": "Asia/Seoul", "india standard time": "Asia/Kolkata",
	"pacific standard time": "America/Los_Angeles", "mountain standard time": "America/Denver",
	"central standard time": "America/Chicago", "eastern standard time": "America/New_York",
	"gmt standard time": "Europe/London", "w. europe standard time": "Europe/Berlin",
	"romance standard time": "Europe/Paris", "aus eastern standard time": "Australia/Sydney",
	"new zealand standard time": "Pacific/Auckland", "utc": "UTC",
}

func calendarZone(zone string) string {
	if mapped := windowsCalendarZones[strings.ToLower(zone)]; mapped != "" {
		return mapped
	}
	return zone
}

func parseICSTimeFallback(raw string) time.Time {
	for _, layout := range []string{"20060102T150405Z", "20060102T150405", "20060102"} {
		loc := time.Local
		if strings.HasSuffix(layout, "Z") {
			loc = time.UTC
		}
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(raw), loc); err == nil {
			return t
		}
	}
	return time.Time{}
}

func icsDateOnly(p *ical.Prop) bool {
	return p.ValueType() == ical.ValueDate || (p.ValueType() == ical.ValueDefault && len(p.Value) == 8)
}

func parseEventTime(ev ical.Event, method string) (start, end time.Time, allDay bool, zone string, err error) {
	p := ev.Props.Get(ical.PropDateTimeStart)
	if p == nil && ev.Props.Get(ical.PropDateTimeEnd) == nil && (method == "REPLY" || method == "CANCEL") {
		return
	}
	if p == nil {
		err = fmt.Errorf("日程邀请缺少开始时间")
		return
	}
	for _, name := range []string{ical.PropDateTimeStart, ical.PropDateTimeEnd} {
		for _, prop := range ev.Props.Values(name) {
			if tz := prop.Params.Get(ical.PropTimezoneID); tz != "" {
				prop.Params.Set(ical.PropTimezoneID, calendarZone(tz))
			}
		}
	}
	allDay = icsDateOnly(p)
	loc := time.Local
	if allDay {
		// DATE 是不带时区的民用日期，用 UTC 零点存储以免跨时区显示成前一天。
		loc = time.UTC
	}
	start, err = ev.DateTimeStart(loc)
	if (err != nil || start.IsZero()) && !allDay && p.ValueType() == ical.ValueDefault && p.Params.Get(ical.PropTimezoneID) == "" {
		start = parseICSTimeFallback(p.Value)
		if !start.IsZero() {
			err = nil
		}
	}
	if err != nil || start.IsZero() {
		err = fmt.Errorf("日程邀请的开始时间无效或时区不受支持")
		return
	}
	if endProp := ev.Props.Get(ical.PropDateTimeEnd); endProp != nil && icsDateOnly(endProp) != allDay {
		err = fmt.Errorf("日程邀请的起止时间类型不一致")
		return
	}
	if ev.Props.Get(ical.PropDateTimeEnd) == nil && ev.Props.Get(ical.PropDuration) == nil {
		end = start.Add(time.Hour)
		if allDay {
			end = start.AddDate(0, 0, 1)
		}
	} else {
		end, err = ev.DateTimeEnd(loc)
	}
	// 部分企业邮箱将单日全天事件的 DTEND 写成当天，内部统一使用不含结束日的区间。
	if err == nil && allDay && ev.Props.Get(ical.PropDateTimeEnd) != nil && end.Equal(start) {
		end = start.AddDate(0, 0, 1)
	}
	if err != nil || !end.After(start) || (allDay && end.Sub(start)%(24*time.Hour) != 0) {
		err = fmt.Errorf("日程邀请的结束时间无效")
		return
	}
	zone = start.Location().String()
	return start, end.In(start.Location()), allDay, zone, nil
}

func calendarTimeText(start, end time.Time, allDay bool) string {
	if allDay {
		last := end.AddDate(0, 0, -1)
		if last.Equal(start) {
			return start.Format("2006-01-02") + " 全天"
		}
		return start.Format("2006-01-02") + " – " + last.Format("2006-01-02") + " 全天"
	}
	layout := "15:04"
	if start.Format("2006-01-02") != end.Format("2006-01-02") {
		layout = "2006-01-02 15:04"
	}
	return start.Format("2006-01-02 15:04") + " – " + end.Format(layout)
}
