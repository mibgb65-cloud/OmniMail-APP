package mcpserver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
)

func (m *Manager) toolUpsertCalendarEvent(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		UID         string `json:"uid"`
		AccountID   string `json:"accountId"`
		Title       string `json:"title"`
		StartAtMs   int64  `json:"startAtMs"`
		EndAtMs     int64  `json:"endAtMs"`
		StartTime   string `json:"startTime"`
		EndTime     string `json:"endTime"`
		IsAllDay    bool   `json:"isAllDay"`
		Timezone    string `json:"timezone"`
		Location    string `json:"location"`
		MeetingLink string `json:"meetingLink"`
		Description string `json:"description"`
	}
	if json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "解析日程写入参数失败")
	}
	startMs, err := parseTimeOrUnixMs(in.StartAtMs, in.StartTime)
	if err != nil {
		return toolOutcome{}, err
	}
	endMs, err := parseTimeOrUnixMs(in.EndAtMs, in.EndTime)
	if err != nil {
		return toolOutcome{}, err
	}
	title := strings.TrimSpace(in.Title)
	calInput := mailproto.ComposeCalendarInput{
		Enabled: true, UID: strings.TrimSpace(in.UID), Title: title,
		StartAtMs: startMs, EndAtMs: endMs, IsAllDay: in.IsAllDay,
		Timezone: strings.TrimSpace(in.Timezone), Location: strings.TrimSpace(in.Location),
		MeetingLink: strings.TrimSpace(in.MeetingLink), Description: strings.TrimSpace(in.Description),
	}
	if title == "" || startMs <= 0 || endMs <= startMs || endMs >= 253402300800000 ||
		(in.IsAllDay && (startMs%86400_000 != 0 || endMs%86400_000 != 0)) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "日程标题或起止时间区间无效")
	}
	if vErr := calInput.Validate(); vErr != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, vErr.Error())
	}
	allowedList, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(allowedList) == 0 {
		return toolOutcome{Summary: "无可用授权邮箱写入日程"}, apperr.New(apperr.CodeMcpForbidden, "当前工作空间没有可用于关联日程的邮箱账号")
	}
	accID := strings.TrimSpace(in.AccountID)
	if accID == "" {
		accID = allowedList[0].ID
	} else if _, ok := allowedMap[accID]; !ok {
		return toolOutcome{Summary: "向未授权邮箱写入日程"}, apperr.New(apperr.CodeMcpForbidden, "指定邮箱不在允许范围内")
	}
	uid := calInput.UID
	if uid == "" {
		b := make([]byte, 6)
		_, _ = rand.Read(b)
		uid = fmt.Sprintf("agent-%d-%s@omnimail.local", time.Now().UnixMilli(), hex.EncodeToString(b))
	}
	nowMs := time.Now().UnixMilli()
	_, err = gctx.execCalendarChange(`
		INSERT INTO calendar_events (
			uid, account_id, message_id, title, start_at, end_at, is_all_day, timezone,
			location, meeting_link, description, rsvp_status, method, source, updated_at
		) VALUES (?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, 'accepted', 'PUBLISH', 'agent', ?)
		ON CONFLICT(uid, account_id) DO UPDATE SET
			title=excluded.title, start_at=excluded.start_at, end_at=excluded.end_at,
			is_all_day=excluded.is_all_day, timezone=excluded.timezone, location=excluded.location,
			meeting_link=excluded.meeting_link, description=excluded.description,
			source='agent', updated_at=excluded.updated_at,
			reminded_at=CASE WHEN calendar_events.start_at=excluded.start_at THEN calendar_events.reminded_at ELSE 0 END
	`, uid, accID, title, startMs, endMs, in.IsAllDay, calInput.Timezone, calInput.Location, calInput.MeetingLink, calInput.Description, nowMs)
	if err != nil {
		return toolOutcome{}, err
	}
	if m.bus != nil {
		m.bus.Emit(events.CalendarUpdated, events.CalendarChangedPayload{
			ProfileID: gctx.Session.Meta.ID, AccountID: accID,
		})
	}
	return toolOutcome{
		Data:    map[string]any{"uid": uid, "accountId": accID, "title": title, "startAtMs": startMs, "endAtMs": endMs, "source": "agent"},
		Summary: "写入本地日程 · " + truncatePreviewRunes(title, 48),
	}, nil
}
