package ai

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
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
	state, err := g.readCalendarSuggestion(ctx, sess, mailID, timezone)
	if err != nil {
		return nil, err
	}
	if state.cached != nil {
		return state.cached, nil
	}
	if !consent {
		return nil, apperr.New(apperr.CodeAiConsentRequired, "本次日程提取需要确认发送邮件内容")
	}
	mailCtx, err := state.mail.prepare(ctx, sess.DB, state.settings, consent, false)
	if err != nil {
		return nil, err
	}
	reference := time.UnixMilli(state.received).In(state.location).Format(time.RFC3339)
	prompt := mailPromptBoundary + "从邮件提取一个明确的会议或日程。不要从签名、引用旧信或普通截止日期提取。没有明确起止时间就返回 event:null；不要猜测缺失时间。" +
		fmt.Sprintf("相对日期的参考是邮件收取时间 %s，未写时区时用 %s。返回 {event:{title,start,end,isAllDay,location,meetingLink,description}}。"+
			"带时段的起止时间必须为有偏移的 RFC3339；全天用 YYYY-MM-DD，结束日期为不含边界。不要虚构链接或地点。", reference, state.location.String())
	var result struct {
		Event *ExtractedCalendarEvent `json:"event"`
	}
	provider := resolveProviderConfig(sess, state.settings)
	if err := requestMailInsight(ctx, provider, prompt, mailCtx, &result); err != nil {
		return nil, err
	}
	if result.Event == nil {
		return nil, nil
	}
	event, err := normalizeCalendarSuggestion(*result.Event, state.location.String())
	if err != nil {
		return nil, err
	}
	if _, err := saveMailInsight(ctx, sess.DB, mailID, provider.Model, "",
		map[string]any{"suggestedEvents": []ExtractedCalendarEvent{*result.Event}}, false); err != nil {
		return nil, err
	}
	return compareCalendarSuggestion(sess.DB, state.accountID, mailID, event), nil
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
