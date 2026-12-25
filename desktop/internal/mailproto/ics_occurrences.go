package mailproto

import (
	"time"

	"github.com/teambition/rrule-go"
)

// ValidRule 供忙闲核对使用，无法展开的重复项会使整段查询失去依据。
func (s *InviteSchedule) ValidRule(start int64, zone string) bool {
	if s == nil || s.Rule == "" {
		return s == nil || s.Frequency == ""
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return false
	}
	return inviteRule(s.Rule, time.UnixMilli(start).In(loc)) != nil
}

// Starts 返回半开时间窗内的开始时刻。全天事件一律以 UTC 零点携带民用日期。
func (s *InviteSchedule) Starts(start int64, zone string, from, to int64, limit int) []int64 {
	if from >= to || limit < 1 {
		return nil
	}
	if s == nil || s.Rule == "" {
		if from <= start && start < to {
			return []int64{start}
		}
		return nil
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.Local
	}
	anchor := time.UnixMilli(start).In(loc)
	rule := inviteRule(s.Rule, anchor)
	if rule == nil {
		return (*InviteSchedule)(nil).Starts(start, zone, from, to, limit)
	}
	var dates rrule.Set
	dates.RRule(rule)
	dates.RDate(anchor)
	for _, at := range s.Added {
		dates.RDate(time.UnixMilli(at))
	}
	for _, at := range s.Excluded {
		dates.ExDate(time.UnixMilli(at))
	}
	var starts []int64
	next := dates.Iterator()
	for at, ok := next(); ok && at.UnixMilli() < to; at, ok = next() {
		if at.UnixMilli() >= from {
			starts = append(starts, at.UnixMilli())
			if len(starts) == limit {
				break
			}
		}
	}
	return starts
}
