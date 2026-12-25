package automation

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"omnimail/internal/conditions"
	"omnimail/internal/mailproto"
)

type appointment struct {
	uid, account, source, title, method, rsvp, organizer, attendees, zone, schedule string
	start, end, completed                                                           int64
	allDay                                                                          bool
}

func appointmentAt(tx *sql.Tx, account, uid string) (appointment, error) {
	var a appointment
	err := tx.QueryRow(`SELECT uid,account_id,source,title,method,rsvp_status,organizer_email,attendees_json,timezone,schedule_json,start_at,end_at,completed_at,is_all_day
 FROM calendar_events WHERE account_id=? AND uid=?`, account, uid).Scan(&a.uid, &a.account, &a.source, &a.title, &a.method, &a.rsvp, &a.organizer, &a.attendees, &a.zone, &a.schedule, &a.start, &a.end, &a.completed, &a.allDay)
	return a, err
}

func (a appointment) values(e Event) conditions.Values {
	v := conditions.Values{}
	v.Set("account", a.account)
	v.Set("subject", a.title)
	v.Set("title", a.title)
	v.Set("rsvp", a.rsvp)
	v.Set("organizer", a.organizer)
	v.Flag("completed", a.completed > 0)
	v.Time(time.UnixMilli(localCalendarTime(a.occurrence(e), a.allDay)))
	v["attendee"] = nil
	var participants []mailproto.CalendarAttendee
	_ = json.Unmarshal([]byte(a.attendees), &participants)
	for _, p := range participants {
		v["attendee"] = append(v["attendee"], p.Email)
	}
	v.Number("participant_count", int64(len(participants)))
	return v
}

func (a appointment) occurrence(e Event) int64 {
	if e.Name == "calendar_time" {
		at, _ := strconv.ParseInt(e.Value, 10, 64)
		return at
	}
	return a.start
}

func currentCalendar(tx *sql.Tx, w *Workflow, ref Reference, e Event, now time.Time) (bool, error) {
	a, err := appointmentAt(tx, ref.Account, ref.ID)
	if err != nil {
		return false, err
	}
	if e.Name == "calendar_time" {
		at := a.occurrence(e)
		if a.method == "CANCEL" || a.rsvp == "declined" || e.Previous != number(a.start)+"/"+number(a.end) {
			return false, nil
		}
		if oneOf(w.Event, "meeting_before", "todo_due") && localCalendarTime(at, a.allDay) <= now.UnixMilli() {
			return false, nil
		}
		if len(mailproto.DecodeSchedule(a.schedule).Starts(a.start, a.zone, at, at+1, 1)) == 0 {
			return false, nil
		}
	}
	if oneOf(w.Event, "todo_due", "todo_overdue", "todo_reopened") && a.completed > 0 || w.Event == "todo_completed" && a.completed == 0 {
		return false, nil
	}
	if w.Event == "meeting_cancelled" && a.method != "CANCEL" || oneOf(w.Event, "rsvp", "meeting_changed") && a.method == "CANCEL" {
		return false, nil
	}
	return w.match(a.values(e)), nil
}

func calendarEvent(tx *sql.Tx, t Task, e Event) error {
	a, err := appointmentAt(tx, e.Account, e.Object)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	w := t.Workflow
	if w.Event == "todo_created" && !oneOf(a.source, "manual", "ai_extracted") {
		return nil
	}
	if e.Name == "todo_state" && (e.Value != "0") != (w.Event == "todo_completed") {
		return nil
	}
	v := a.values(e)
	v.Set("changed_value", e.Value)
	if !w.match(v) {
		return nil
	}
	key := "calendar:" + number(e.ID)
	if e.Name == "calendar_time" {
		key = "occurrence:" + fingerprint(a.uid, a.account, e.Value, w.Event)
	}
	return enqueue(tx, t, e, []Reference{{"calendar", a.uid, a.account}}, key, e.At)
}

func localCalendarTime(at int64, allDay bool) int64 {
	if !allDay {
		return at
	}
	d := time.UnixMilli(at).UTC()
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local).UnixMilli()
}

func scanCalendar(tx *sql.Tx, t Task, since, now int64) error {
	w := t.Workflow
	rows, err := tx.Query(`SELECT account_id,uid FROM calendar_events WHERE method<>'CANCEL' AND rsvp_status<>'declined'
 AND (end_at>=? OR schedule_json<>'') AND start_at<?`, since-86400000, addMinutes(now, w.Minutes+1441))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var account, uid string
		if err = rows.Scan(&account, &uid); err != nil {
			return err
		}
		if !w.allowsAccount(account) {
			continue
		}
		a, err := appointmentAt(tx, account, uid)
		if err != nil {
			return err
		}
		todo := strings.HasPrefix(w.Event, "todo_")
		if todo && a.completed > 0 || !todo && (a.source == "manual" || a.method == "PUBLISH") {
			continue
		}
		duration := a.end - a.start
		offset := int64(-w.Minutes) * 60000
		if w.Event == "meeting_end" || w.Event == "todo_overdue" {
			offset = duration
		}
		starts := mailproto.DecodeSchedule(a.schedule).Starts(a.start, a.zone, since-offset-86400000, now-offset+86400001, 2048)
		for _, at := range starts {
			due := localCalendarTime(at, a.allDay) + offset
			if due <= since || due > now {
				continue
			}
			if offset < 0 && localCalendarTime(at, a.allDay) <= now {
				continue
			}
			e := Event{Name: "calendar_time", Account: account, Object: uid, Value: number(at), Previous: number(a.start) + "/" + number(a.end), At: now}
			if err = calendarEvent(tx, t, e); err != nil {
				return err
			}
		}
	}
	return rows.Err()
}
