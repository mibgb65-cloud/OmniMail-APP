package ai

import (
	"context"
	"database/sql"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"strings"
	"time"
)

type calendarSuggestionState struct {
	mail      guardedMail
	settings  config.AppSettings
	accountID string
	received  int64
	location  *time.Location
	cached    *CalendarSuggestion
}

// 被动读取只访问本地结果。未命中返回 nil，不请求模型或跳过确认。
func (g *Gateway) GetCachedCalendarSuggestion(callCtx context.Context, sess *profilemgr.Session, mailID, timezone string) (*CalendarSuggestion, error) {
	mailID = strings.TrimSpace(mailID)
	ctx, done, err := g.startMailRequest(callCtx, sess, mailID, "", "")
	if err != nil {
		return nil, err
	}
	defer done()
	state, err := g.readCalendarSuggestion(ctx, sess, mailID, timezone)
	return state.cached, err
}

func (g *Gateway) readCalendarSuggestion(ctx context.Context, sess *profilemgr.Session, mailID, timezone string) (calendarSuggestionState, error) {
	var state calendarSuggestionState
	if len(timezone) > 128 {
		return state, apperr.New(apperr.CodeInvalidInput, "日程时区无效")
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return state, apperr.New(apperr.CodeInvalidInput, "日程时区无效")
	}
	var invite string
	var hasICS bool
	if err := sess.DB.QueryRowContext(ctx, `SELECT m.account_id,m.received_at,m.meeting_invite_json,
		EXISTS(SELECT 1 FROM attachments a WHERE a.message_id=m.id AND (lower(a.ext)='ics' OR lower(a.mime_type) LIKE 'text/calendar%'))
		FROM messages m WHERE m.id=?`, mailID).
		Scan(&state.accountID, &state.received, &invite, &hasICS); err != nil {
		return state, err
	}
	if invite != "" || hasICS {
		return state, apperr.New(apperr.CodeInvalidInput, "此邮件已包含日程邀请")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	state.settings = settings
	state.location = loc
	mail, err := loadGuardedMail(ctx, sess.DB, settings, mailID, false, false)
	if err != nil {
		return state, err
	}
	state.mail = mail
	var saved mailproto.ComposeCalendarInput
	err = sess.DB.QueryRowContext(ctx, `SELECT title,start_at,end_at,is_all_day,timezone,location,meeting_link,description
		FROM calendar_events WHERE uid=? AND account_id=? AND source='ai_extracted'`, "extracted-"+mailID, state.accountID).
		Scan(&saved.Title, &saved.StartAtMs, &saved.EndAtMs, &saved.IsAllDay, &saved.Timezone,
			&saved.Location, &saved.MeetingLink, &saved.Description)
	if err == nil {
		state.cached = &CalendarSuggestion{Event: saved, Saved: true}
		return state, nil
	}
	if err != sql.ErrNoRows {
		return state, err
	}
	if cached, _, err := g.GetCachedInsight(ctx, sess.DB, mailID); err != nil {
		return state, err
	} else if cached != nil && len(cached.SuggestedEvents) > 0 {
		if event, err := normalizeCalendarSuggestion(cached.SuggestedEvents[0], loc.String()); err == nil {
			state.cached = compareCalendarSuggestion(sess.DB, state.accountID, mailID, event)
			return state, nil
		}
	}

	return state, nil
}
