package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
)

type CalendarEvent struct {
	Schedule       *mailproto.InviteSchedule    `json:"schedule,omitempty"`
	CompletedAtMs  int64                        `json:"completedAtMs"`
	UID            string                       `json:"uid"`
	AccountID      string                       `json:"accountId"`
	MessageID      string                       `json:"messageId"`
	Title          string                       `json:"title"`
	StartAtMs      int64                        `json:"startAtMs"`
	EndAtMs        int64                        `json:"endAtMs"`
	IsAllDay       bool                         `json:"isAllDay"`
	Timezone       string                       `json:"timezone"`
	OrganizerName  string                       `json:"organizerName"`
	OrganizerEmail string                       `json:"organizerEmail"`
	Location       string                       `json:"location"`
	MeetingLink    string                       `json:"meetingLink"`
	Description    string                       `json:"description"`
	RSVP           string                       `json:"rsvp"`
	Method         string                       `json:"method"`
	Source         string                       `json:"source"`
	Sequence       int                          `json:"sequence"`
	PrevStartAtMs  int64                        `json:"prevStartAtMs"`
	PrevEndAtMs    int64                        `json:"prevEndAtMs"`
	Attendees      []mailproto.CalendarAttendee `json:"attendees"`
	MailSubject    string                       `json:"mailSubject"`
	MailSnippet    string                       `json:"mailSnippet"`
	Conflict       bool                         `json:"conflict"`
}

func (s *MailService) ListCalendarEvents(ctx context.Context, startAtMs, endAtMs int64) ([]CalendarEvent, error) {
	if startAtMs <= 0 || endAtMs <= startAtMs || endAtMs >= 253402300800000 ||
		endAtMs-startAtMs > (62*24*time.Hour).Milliseconds() {
		return nil, apperr.New(apperr.CodeInvalidInput, "日历查询范围无效")
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return listCalendarEvents(ctx, sess.DB, startAtMs, endAtMs)
}

func listCalendarEvents(ctx context.Context, db *sql.DB, startAtMs, endAtMs int64) ([]CalendarEvent, error) {
	rows, err := db.QueryContext(ctx, `SELECT e.completed_at,e.uid,e.account_id,coalesce(m.id,''),e.title,e.start_at,e.end_at,e.is_all_day,
		e.timezone,e.organizer_name,e.organizer_email,e.location,e.meeting_link,e.description,e.rsvp_status,e.method,
		e.source,e.sequence,e.prev_start_at,e.prev_end_at,e.attendees_json,coalesce(m.subject,''),coalesce(m.snippet,''),e.schedule_json
		FROM calendar_events e LEFT JOIN messages m ON m.id=e.message_id
		WHERE e.start_at<? AND (e.end_at>? OR e.schedule_json<>'') ORDER BY e.start_at,e.account_id,e.uid`, endAtMs, startAtMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CalendarEvent{}
	for rows.Next() {
		var item CalendarEvent
		var attendeeJSON, scheduleJSON string
		if err := rows.Scan(&item.CompletedAtMs, &item.UID, &item.AccountID, &item.MessageID, &item.Title, &item.StartAtMs, &item.EndAtMs,
			&item.IsAllDay, &item.Timezone, &item.OrganizerName, &item.OrganizerEmail, &item.Location, &item.MeetingLink,
			&item.Description, &item.RSVP, &item.Method, &item.Source, &item.Sequence, &item.PrevStartAtMs, &item.PrevEndAtMs,
			&attendeeJSON, &item.MailSubject, &item.MailSnippet, &scheduleJSON); err != nil {
			return nil, err
		}
		item.Schedule = mailproto.DecodeSchedule(scheduleJSON)
		duration := item.EndAtMs - item.StartAtMs
		starts := item.Schedule.Starts(item.StartAtMs, item.Timezone, startAtMs-duration+1, endAtMs, 2001-len(out))
		if len(starts) == 0 || duration <= 0 {
			continue
		}
		if len(out)+len(starts) > 2000 {
			return nil, apperr.New(apperr.CodeInvalidInput, "日程数量过多，请缩小查询范围")
		}
		if json.Unmarshal([]byte(attendeeJSON), &item.Attendees) != nil || item.Attendees == nil {
			item.Attendees = []mailproto.CalendarAttendee{}
		}
		for _, start := range starts {
			item.StartAtMs, item.EndAtMs = start, start+duration
			out = append(out, item)
		}
	}
	sortAndMarkConflicts(out)
	return out, rows.Err()
}

func (s *MailService) SaveCalendarNote(ctx context.Context, accountID, sourceMailID string, input mailproto.ComposeCalendarInput) error {
	accountID, sourceMailID = strings.TrimSpace(accountID), strings.TrimSpace(sourceMailID)
	if len(accountID) > 512 || len(sourceMailID) > 512 {
		return apperr.New(apperr.CodeInvalidInput, "无效的邮箱或邮件标识")
	}
	if err := validateCalendarNote(input); err != nil {
		return err
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	tx, err := sess.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	source, uid := "manual", calendarNoteID()
	if sourceMailID != "" {
		if err := tx.QueryRowContext(ctx, `SELECT account_id FROM messages WHERE id=? AND meeting_invite_json=''
			AND folder NOT IN ('spam','trash','drafts')`, sourceMailID).Scan(&accountID); err != nil {
			return apperr.New(apperr.CodeNotFound, "找不到可关联的非邀请邮件")
		}
		source, uid = "ai_extracted", "extracted-"+sourceMailID
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM accounts WHERE id=?)`, accountID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return apperr.New(apperr.CodeInvalidInput, "请选择当前空间中的邮箱")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO calendar_events
		(uid,account_id,message_id,title,start_at,end_at,is_all_day,timezone,location,meeting_link,description,
		rsvp_status,method,source,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,'accepted','PUBLISH',?,?)
		ON CONFLICT(uid,account_id) DO UPDATE SET title=excluded.title,start_at=excluded.start_at,end_at=excluded.end_at,
		is_all_day=excluded.is_all_day,timezone=excluded.timezone,location=excluded.location,meeting_link=excluded.meeting_link,
		description=excluded.description,updated_at=excluded.updated_at,
		reminded_at=CASE WHEN calendar_events.start_at=excluded.start_at THEN calendar_events.reminded_at ELSE 0 END`,
		uid, accountID, sourceMailID, strings.TrimSpace(input.Title), input.StartAtMs, input.EndAtMs, input.IsAllDay,
		input.Timezone, input.Location, input.MeetingLink, input.Description, source, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if s.bus != nil {
		s.bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{
			ProfileID: sess.Meta.ID, AccountID: accountID, MessageID: sourceMailID,
		})
	}
	return nil
}

func validateCalendarNote(input mailproto.ComposeCalendarInput) error {
	if strings.TrimSpace(input.Title) == "" || input.StartAtMs <= 0 || input.EndAtMs <= input.StartAtMs ||
		input.EndAtMs >= 253402300800000 || (input.IsAllDay && (input.StartAtMs%86400000 != 0 || input.EndAtMs%86400000 != 0)) {
		return apperr.New(apperr.CodeInvalidInput, "日程标题或时间范围无效")
	}
	if err := input.Validate(); err != nil {
		return apperr.New(apperr.CodeInvalidInput, err.Error())
	}
	return nil
}

func calendarNoteID() string {
	return "note-" + time.Now().Format("20060102T150405.000000000") + "@omnimail.local"
}
