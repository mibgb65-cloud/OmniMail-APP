package mailproto

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type calendarDB interface {
	QueryRow(string, ...any) *sql.Row
	Exec(string, ...any) (sql.Result, error)
}

// CheckAndUpsertCalendarConflict 保留调用入口；同步流水线在取得邮件 ID 后单独写入。
func CheckAndUpsertCalendarConflict(q calendarDB, accountID, msgID string, inv *ParsedMeetingInvite) {
	if inv == nil {
		return
	}
	CheckCalendarConflict(q, accountID, inv)
	if msgID != "" {
		_, _, _ = SaveCalendarInvite(q, accountID, msgID, "ics", inv)
	}
}

func CheckCalendarConflict(q calendarDB, accountID string, inv *ParsedMeetingInvite) {
	if inv.Method == "CANCEL" || inv.Method == "REPLY" || inv.EndAtMs <= inv.StartAtMs {
		return
	}
	var title string
	var start, end int64
	err := q.QueryRow(`SELECT title, start_at, end_at FROM calendar_events
		WHERE NOT (uid=? AND account_id=?) AND method != 'CANCEL'
		  AND rsvp_status IN ('accepted', 'tentative', 'organizer')
		  AND is_all_day=? AND start_at < ? AND end_at > ?
		ORDER BY start_at LIMIT 1`, inv.UID, accountID, inv.IsAllDay, inv.EndAtMs, inv.StartAtMs).Scan(&title, &start, &end)
	inv.ConflictStatus, inv.ConflictHint = "free", ""
	if err == nil {
		inv.ConflictStatus = "conflict"
		inv.ConflictHint = fmt.Sprintf("与「%s」(%s-%s) 时间重叠", title,
			time.UnixMilli(start).Format("15:04"), time.UnixMilli(end).Format("15:04"))
	}
}

// SaveCalendarInvite 返回当前日程是否修改、需要刷新的原邮件 ID。
func SaveCalendarInvite(q calendarDB, accountID, msgID, source string, inv *ParsedMeetingInvite) (bool, string, error) {
	if inv == nil || inv.UID == "" || inv.Method == "REPLY" || msgID == "" {
		return false, "", nil
	}
	sequence, _ := strconv.Atoi(inv.Sequence)
	var oldID, oldMethod, oldRSVP, oldZone, oldOrg, oldSource string
	var oldSeq int
	var oldStart, oldEnd, prevStart, prevEnd int64
	var oldAllDay bool
	err := q.QueryRow(`SELECT message_id, method, rsvp_status, sequence, start_at, end_at, is_all_day, timezone,
		prev_start_at, prev_end_at, organizer_email, source FROM calendar_events WHERE uid=? AND account_id=?`,
		inv.UID, accountID).Scan(&oldID, &oldMethod, &oldRSVP, &oldSeq, &oldStart, &oldEnd, &oldAllDay, &oldZone,
		&prevStart, &prevEnd, &oldOrg, &oldSource)
	switch err {
	case nil:
		legacy := oldOrg == "" && oldID == ""
		if sequence < oldSeq || (oldOrg != "" && !strings.EqualFold(oldOrg, inv.OrganizerEmail)) ||
			(sequence == oldSeq && !legacy && (oldMethod == "CANCEL" || (inv.Method != "CANCEL" && oldID != ""))) {
			return false, "", nil
		}
		if inv.Method == "CANCEL" {
			// 保留原邀请的内容与入口，即使取消通知没有 DTSTART、SUMMARY 或参会者。
			_, err := q.Exec(`UPDATE calendar_events SET method='CANCEL', rsvp_status='declined', sequence=?, updated_at=?
				WHERE uid=? AND account_id=?`, sequence, time.Now().UnixMilli(), inv.UID, accountID)
			return err == nil, oldID, err
		}
		if inv.StartAtMs != oldStart || inv.EndAtMs != oldEnd {
			if sequence > oldSeq {
				prevStart, prevEnd = oldStart, oldEnd
				loc := time.Local
				if oldAllDay {
					loc = time.UTC
				} else if zone, err := time.LoadLocation(oldZone); oldZone != "" && err == nil {
					loc = zone
				}
				inv.PrevDateTimeText = calendarTimeText(time.UnixMilli(oldStart).In(loc), time.UnixMilli(oldEnd).In(loc), oldAllDay)
			}
		} else if inv.RSVP == "pending" && oldMethod != "CANCEL" {
			inv.RSVP = oldRSVP
		}
		if oldSource == "compose" {
			source = oldSource
		}
	case sql.ErrNoRows:
		// 先见到的取消可作为墓碑阻止稍后同步的旧邀请复活。
		if inv.Method != "CANCEL" && inv.EndAtMs <= inv.StartAtMs {
			return false, "", nil
		}
	default:
		return false, "", err
	}
	attendees, err := json.Marshal(inv.Attendees)
	if err != nil {
		return false, "", err
	}
	_, err = q.Exec(`INSERT INTO calendar_events(uid,account_id,message_id,title,start_at,end_at,rsvp_status,
		organizer_name,organizer_email,location,meeting_link,description,is_all_day,timezone,sequence,
		method,source,attendees_json,prev_start_at,prev_end_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(uid,account_id) DO UPDATE SET message_id=excluded.message_id,title=excluded.title,
		start_at=excluded.start_at,end_at=excluded.end_at,rsvp_status=excluded.rsvp_status,
		organizer_name=excluded.organizer_name,organizer_email=excluded.organizer_email,location=excluded.location,
		meeting_link=excluded.meeting_link,description=excluded.description,is_all_day=excluded.is_all_day,
		timezone=excluded.timezone,sequence=excluded.sequence,method=excluded.method,source=excluded.source,
		attendees_json=excluded.attendees_json,prev_start_at=excluded.prev_start_at,prev_end_at=excluded.prev_end_at,
		reminded_at=CASE WHEN calendar_events.start_at=excluded.start_at THEN calendar_events.reminded_at ELSE 0 END,
		updated_at=excluded.updated_at`, inv.UID, accountID, msgID, inv.Title, inv.StartAtMs, inv.EndAtMs, inv.RSVP,
		inv.OrganizerName, inv.OrganizerEmail, inv.LocationText, inv.MeetingLink, inv.Description, inv.IsAllDay,
		inv.Timezone, sequence, inv.Method, source, string(attendees), prevStart, prevEnd, time.Now().UnixMilli())
	return err == nil, oldID, err
}

func ApplyCalendarReply(q calendarDB, accountID, accountEmail, sender string, inv *ParsedMeetingInvite) (string, error) {
	var messageID, attendeesJSON, method, organizer string
	var sequence int
	err := q.QueryRow(`SELECT message_id, attendees_json, method, organizer_email, sequence FROM calendar_events
		WHERE uid=? AND account_id=?`, inv.UID, accountID).Scan(&messageID, &attendeesJSON, &method, &organizer, &sequence)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if messageID == "" || method == "CANCEL" || !strings.EqualFold(organizer, accountEmail) ||
		!strings.EqualFold(organizer, inv.OrganizerEmail) || strconv.Itoa(sequence) != inv.Sequence {
		return "", nil
	}
	var attendees []CalendarAttendee
	if err := json.Unmarshal([]byte(attendeesJSON), &attendees); err != nil {
		return "", err
	}
	for _, reply := range inv.Attendees {
		if !strings.EqualFold(reply.Email, sender) || (reply.Status != "accepted" && reply.Status != "tentative" && reply.Status != "declined") {
			continue
		}
		for i := range attendees {
			if !strings.EqualFold(attendees[i].Email, reply.Email) || attendees[i].Status == "organizer" {
				continue
			}
			if attendees[i].Status == reply.Status {
				return "", nil
			}
			attendees[i].Status = reply.Status
			data, err := json.Marshal(attendees)
			if err != nil {
				return "", err
			}
			if _, err = q.Exec(`UPDATE calendar_events SET attendees_json=?, updated_at=? WHERE uid=? AND account_id=?`,
				string(data), time.Now().UnixMilli(), inv.UID, accountID); err != nil {
				return "", err
			}
			_, err = q.Exec(`UPDATE messages SET meeting_invite_json=json_set(meeting_invite_json,'$.attendees',json(?))
				WHERE id=? AND json_valid(meeting_invite_json)`, string(data), messageID)
			return messageID, err
		}
	}
	return "", nil
}
