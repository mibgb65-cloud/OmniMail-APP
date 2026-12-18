package mailproto

import (
	"fmt"
	"time"
)

// 邀请卡检查首年内的重复时段，日历视图则针对当前查询范围逐次检查。
func CheckCalendarConflict(q calendarDB, accountID string, inv *ParsedMeetingInvite) {
	if inv.Method == "CANCEL" || inv.Method == "REPLY" || inv.EndAtMs <= inv.StartAtMs {
		return
	}
	inv.ConflictStatus, inv.ConflictHint = "free", ""
	duration := inv.EndAtMs - inv.StartAtMs
	until := inv.StartAtMs + (366 * 24 * time.Hour).Milliseconds()
	starts := inv.Schedule.Starts(inv.StartAtMs, inv.Timezone, inv.StartAtMs, until, 366)
	if len(starts) == 0 {
		return
	}
	end := starts[len(starts)-1] + duration
	rows, err := q.Query(`SELECT title,start_at,end_at,timezone,schedule_json FROM calendar_events
		WHERE NOT (uid=? AND account_id=?) AND method != 'CANCEL'
		  AND rsvp_status IN ('accepted', 'tentative', 'organizer')
		  AND is_all_day=? AND start_at < ? AND (end_at > ? OR schedule_json<>'')
		ORDER BY start_at`, inv.UID, accountID, inv.IsAllDay, end, starts[0])
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var title, zone, raw string
		var start, finish int64
		if err := rows.Scan(&title, &start, &finish, &zone, &raw); err != nil {
			return
		}
		span := finish - start
		other := DecodeSchedule(raw).Starts(start, zone, starts[0]-span+1, end, 1024)
		i := 0
		for _, at := range other {
			for i < len(starts) && starts[i]+duration <= at {
				i++
			}
			if i == len(starts) {
				break
			}
			if starts[i] < at+span {
				loc := time.Local
				if inv.IsAllDay {
					loc = time.UTC
				}
				when := calendarTimeText(time.UnixMilli(at).In(loc), time.UnixMilli(at+span).In(loc), inv.IsAllDay)
				inv.ConflictStatus = "conflict"
				inv.ConflictHint = fmt.Sprintf("与「%s」(%s) 时间重叠", title, when)
				return
			}
		}
	}
}
