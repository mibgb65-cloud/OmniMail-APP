package services

import (
	"cmp"
	"slices"
)

// 按实际发生的时段检查冲突，同一日程的多次重复共用一个回执。
func sortAndMarkConflicts(events []CalendarEvent) {
	slices.SortFunc(events, func(a, b CalendarEvent) int {
		return cmp.Or(cmp.Compare(a.StartAtMs, b.StartAtMs), cmp.Compare(a.AccountID, b.AccountID), cmp.Compare(a.UID, b.UID))
	})
	for i := range events {
		event := &events[i]
		if event.Method == "CANCEL" {
			continue
		}
		for j := i + 1; j < len(events) && events[j].StartAtMs < event.EndAtMs; j++ {
			other := &events[j]
			if other.Method == "CANCEL" || event.IsAllDay != other.IsAllDay ||
				(event.AccountID == other.AccountID && event.UID == other.UID) {
				continue
			}
			event.Conflict = event.Conflict || blocksCalendarTime(other.RSVP)
			other.Conflict = other.Conflict || blocksCalendarTime(event.RSVP)
		}
	}
}

func blocksCalendarTime(status string) bool {
	return status == "organizer" || status == "accepted" || status == "tentative"
}
