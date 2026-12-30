package omniagent

import (
	"context"
	"errors"
	"slices"
	"time"

	"omnimail/internal/mailproto"
)

type interval struct{ start, end int64 }

type availability struct {
	Slots    []string `json:"available"`
	Conflict bool     `json:"conflict"`
	Coverage string   `json:"coverage"`
}

func freeSlots(ctx context.Context, db sourceDB, ref Source, a arguments) (availability, error) {
	out := availability{Coverage: "指定邮箱已同步至本机的日程", Slots: []string{}}
	start, end, requested, err := a.appointment()
	if err != nil {
		return out, err
	}
	duration := time.Duration(a.Minutes) * time.Minute
	uid := ""
	if ref.Kind == "calendar" {
		uid = ref.ID
	}
	rows, err := db.QueryContext(ctx, `SELECT start_at,end_at,timezone,schedule_json,is_all_day FROM calendar_events
 WHERE account_id=? AND uid<>? AND (message_id IS NULL OR message_id<>?) AND method<>'CANCEL'
 AND rsvp_status IN ('accepted','tentative','organizer') AND start_at<? AND (end_at>? OR schedule_json<>'') LIMIT 2049`, ref.Account, uid, ref.ID, end.Add(24*time.Hour).UnixMilli(), start.Add(-24*time.Hour).UnixMilli())
	if err != nil {
		return out, err
	}
	defer rows.Close()
	var busy []interval
	count := 0
	for rows.Next() {
		count++
		var from, to int64
		var zone, rule string
		var allDay bool
		if err = rows.Scan(&from, &to, &zone, &rule, &allDay); err != nil {
			return out, err
		}
		if count > 2048 || from >= to || len(busy) > 4096 {
			return out, errors.New("日历记录不完整")
		}
		span := to - from
		if allDay {
			zone = "UTC"
		}
		schedule := mailproto.DecodeSchedule(rule)
		if rule != "" && (schedule == nil || !schedule.ValidRule(from, zone)) {
			return out, errors.New("日程重复规则不完整")
		}
		lower, upper := start.UnixMilli()-span+1, end.UnixMilli()
		if allDay {
			lower -= 86400000
			upper += 86400000
		}
		starts := schedule.Starts(from, zone, lower, upper, 1025)
		if len(starts) > 1024 {
			return out, errors.New("重复日程过多")
		}
		for _, at := range starts {
			until := at + span
			if allDay {
				at = localDay(at, start.Location())
				until = localDay(until, start.Location())
			}
			if at >= end.UnixMilli() || until <= start.UnixMilli() {
				continue
			}
			busy = append(busy, interval{at, until})
			if at < requested.Add(duration).UnixMilli() && until > requested.UnixMilli() {
				out.Conflict = true
			}
		}
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	slices.SortFunc(busy, func(x, y interval) int { return time.UnixMilli(x.start).Compare(time.UnixMilli(y.start)) })
	next := start
	for _, item := range append(busy, interval{end.UnixMilli(), end.UnixMilli()}) {
		for next.Add(duration).UnixMilli() <= item.start && len(out.Slots) < 6 {
			out.Slots = append(out.Slots, next.Format(time.RFC3339))
			next = next.Add(duration)
		}
		if next.UnixMilli() < item.end {
			next = time.UnixMilli(item.end).In(start.Location())
		}
	}
	return out, nil
}

// 全天日程以 UTC 零点记录民用日期，按查询日历的本地日界展开。
func localDay(at int64, location *time.Location) int64 {
	year, month, day := time.UnixMilli(at).UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, location).UnixMilli()
}

func (a arguments) appointment() (time.Time, time.Time, time.Time, error) {
	start, end, err := a.window()
	requested, e := time.Parse(time.RFC3339, a.Requested)
	if err != nil || e != nil || a.Minutes < 5 || a.Minutes > 480 || requested.Before(start) || requested.Add(time.Duration(a.Minutes)*time.Minute).After(end) {
		return start, end, requested, ErrScope
	}
	return start, end, requested, nil
}

func (a arguments) window() (time.Time, time.Time, error) {
	from, e1 := time.Parse(time.RFC3339, a.Start)
	to, e2 := time.Parse(time.RFC3339, a.End)
	if e1 != nil || e2 != nil || from.Year() < 1970 || !to.After(from) || !a.History && to.Sub(from) > 31*24*time.Hour {
		return from, to, ErrScope
	}
	return from, to, nil
}
