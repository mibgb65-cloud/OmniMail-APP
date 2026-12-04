package ai

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

type CalendarSuggestion struct {
	Event    mailproto.ComposeCalendarInput `json:"event"`
	Conflict bool                           `json:"conflict"`
	Hint     string                         `json:"hint,omitempty"`
	Saved    bool                           `json:"saved"`
}

type ExtractedCalendarEvent struct {
	Title       string `json:"title"`
	Start       string `json:"start"`
	End         string `json:"end"`
	IsAllDay    bool   `json:"isAllDay"`
	Location    string `json:"location"`
	MeetingLink string `json:"meetingLink"`
	Description string `json:"description"`
}

func (g *Gateway) ExtractCalendarSuggestion(callCtx context.Context, sess *profilemgr.Session, mailID, timezone string, consent bool) (*CalendarSuggestion, error) {
	mailID = strings.TrimSpace(mailID)
	ctx, done, err := g.startMailRequest(callCtx, sess, mailID, "", "")
	if err != nil {
		return nil, err
	}
	defer done()
	if len(timezone) > 128 {
		return nil, apperr.New(apperr.CodeInvalidInput, "日程时区无效")
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, apperr.New(apperr.CodeInvalidInput, "日程时区无效")
	}
	var accountID, invite string
	var hasICS bool
	var received int64
	if err := sess.DB.QueryRowContext(ctx, `SELECT m.account_id,m.received_at,m.meeting_invite_json,
		EXISTS(SELECT 1 FROM attachments a WHERE a.message_id=m.id AND (lower(a.ext)='ics' OR lower(a.mime_type) LIKE 'text/calendar%'))
		FROM messages m WHERE m.id=?`, mailID).
		Scan(&accountID, &received, &invite, &hasICS); err != nil {
		return nil, err
	}
	if invite != "" || hasICS {
		return nil, apperr.New(apperr.CodeInvalidInput, "此邮件已包含日程邀请")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	mail, err := loadGuardedMail(ctx, sess.DB, settings, mailID, false, false)
	if err != nil {
		return nil, err
	}
	var saved mailproto.ComposeCalendarInput
	err = sess.DB.QueryRowContext(ctx, `SELECT title,start_at,end_at,is_all_day,timezone,location,meeting_link,description
		FROM calendar_events WHERE uid=? AND account_id=? AND source='ai_extracted'`, "extracted-"+mailID, accountID).
		Scan(&saved.Title, &saved.StartAtMs, &saved.EndAtMs, &saved.IsAllDay, &saved.Timezone,
			&saved.Location, &saved.MeetingLink, &saved.Description)
	if err == nil {
		return &CalendarSuggestion{Event: saved, Saved: true}, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}
	if cached, _, err := g.GetCachedInsight(ctx, sess.DB, mailID); err != nil {
		return nil, err
	} else if cached != nil && len(cached.SuggestedEvents) > 0 {
		if event, err := normalizeCalendarSuggestion(cached.SuggestedEvents[0], loc.String()); err == nil {
			return compareCalendarSuggestion(sess.DB, accountID, mailID, event), nil
		}
	}
	if !consent {
		return nil, apperr.New(apperr.CodeAiConsentRequired, "本次日程提取需要确认发送邮件内容")
	}
	mailCtx, err := mail.prepare(settings, consent, false)
	if err != nil {
		return nil, err
	}
	reference := time.UnixMilli(received).In(loc).Format(time.RFC3339)
	prompt := mailPromptBoundary + "从邮件提取一个明确的会议或日程。不要从签名、引用旧信或普通截止日期提取。没有明确起止时间就返回 event:null；不要猜测缺失时间。" +
		fmt.Sprintf("相对日期的参考是邮件收取时间 %s，未写时区时用 %s。返回 {event:{title,start,end,isAllDay,location,meetingLink,description}}。"+
			"带时段的起止时间必须为有偏移的 RFC3339；全天用 YYYY-MM-DD，结束日期为不含边界。不要虚构链接或地点。", reference, loc.String())
	var result struct {
		Event *ExtractedCalendarEvent `json:"event"`
	}
	provider := resolveProviderConfig(sess, settings)
	if err := requestMailInsight(ctx, provider, prompt, mailCtx, &result); err != nil {
		return nil, err
	}
	if result.Event == nil {
		return nil, nil
	}
	event, err := normalizeCalendarSuggestion(*result.Event, loc.String())
	if err != nil {
		return nil, err
	}
	if _, err := saveMailInsight(ctx, sess.DB, mailID, provider.Model, "",
		map[string]any{"suggestedEvents": []ExtractedCalendarEvent{*result.Event}}, false); err != nil {
		return nil, err
	}
	return compareCalendarSuggestion(sess.DB, accountID, mailID, event), nil
}

func compareCalendarSuggestion(db *sql.DB, accountID, mailID string, event mailproto.ComposeCalendarInput) *CalendarSuggestion {
	conflict := mailproto.ParsedMeetingInvite{UID: "extracted-" + mailID, StartAtMs: event.StartAtMs, EndAtMs: event.EndAtMs, IsAllDay: event.IsAllDay}
	mailproto.CheckCalendarConflict(db, accountID, &conflict)
	return &CalendarSuggestion{Event: event, Conflict: conflict.ConflictStatus == "conflict", Hint: conflict.ConflictHint}
}

func normalizeCalendarSuggestion(raw ExtractedCalendarEvent, zone string) (mailproto.ComposeCalendarInput, error) {
	layout := time.RFC3339
	if raw.IsAllDay {
		layout = time.DateOnly
	}
	start, startErr := time.Parse(layout, raw.Start)
	end, endErr := time.Parse(layout, raw.End)
	if startErr != nil || endErr != nil || !end.After(start) || start.UnixMilli() <= 0 ||
		end.Sub(start) > 31*24*time.Hour || strings.TrimSpace(raw.Title) == "" {
		return mailproto.ComposeCalendarInput{}, apperr.New(apperr.CodeInvalidInput, "AI 未返回有效的日程时间或标题")
	}
	in := mailproto.ComposeCalendarInput{
		Title: strings.TrimSpace(raw.Title), StartAtMs: start.UnixMilli(), EndAtMs: end.UnixMilli(),
		IsAllDay: raw.IsAllDay, Timezone: zone, Location: strings.TrimSpace(raw.Location),
		MeetingLink: strings.TrimSpace(raw.MeetingLink), Description: strings.TrimSpace(raw.Description),
	}
	if err := in.Validate(); err != nil {
		return mailproto.ComposeCalendarInput{}, apperr.New(apperr.CodeInvalidInput, err.Error())
	}
	return in, nil
}
