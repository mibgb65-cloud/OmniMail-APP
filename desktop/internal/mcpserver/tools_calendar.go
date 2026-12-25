package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

type mcpCalendarEventDTO struct {
	CompletedAtMs  int64                        `json:"completedAtMs"`
	UID            string                       `json:"uid"`
	AccountID      string                       `json:"accountId"`
	MessageID      string                       `json:"messageId,omitempty"`
	Title          string                       `json:"title"`
	StartAtMs      int64                        `json:"startAtMs"`
	EndAtMs        int64                        `json:"endAtMs"`
	IsAllDay       bool                         `json:"isAllDay"`
	Timezone       string                       `json:"timezone,omitempty"`
	OrganizerName  string                       `json:"organizerName,omitempty"`
	OrganizerEmail string                       `json:"organizerEmail,omitempty"`
	Location       string                       `json:"location,omitempty"`
	MeetingLink    string                       `json:"meetingLink,omitempty"`
	Description    string                       `json:"description,omitempty"`
	RSVP           string                       `json:"rsvp"`
	Method         string                       `json:"method"`
	Source         string                       `json:"source"`
	Attendees      []mailproto.CalendarAttendee `json:"attendees"`
	Conflict       bool                         `json:"conflict"`
}

func parseTimeOrUnixMs(rawMs int64, rawISO string) (int64, error) {
	if rawMs > 0 {
		return rawMs, nil
	}
	trimmed := strings.TrimSpace(rawISO)
	if trimmed == "" {
		return 0, apperr.New(apperr.CodeInvalidInput, "缺少时间参数")
	}
	if len(trimmed) == 10 {
		if d, err := time.ParseInLocation("2006-01-02", trimmed, time.Local); err == nil {
			return d.UnixMilli(), nil
		}
	}
	if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return t.UnixMilli(), nil
	}
	return 0, apperr.New(apperr.CodeInvalidInput, "时间格式无效，请使用 Unix 毫秒时间戳或 RFC3339 / YYYY-MM-DD")
}

func (m *Manager) toolListCalendarEvents(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		readPageInput
		StartAtMs int64  `json:"startAtMs"`
		EndAtMs   int64  `json:"endAtMs"`
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
		AccountID string `json:"accountId"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的日程查询参数")
	}
	startMs, err := parseTimeOrUnixMs(in.StartAtMs, in.StartDate)
	if err != nil {
		now := time.Now()
		startMs = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixMilli()
	}
	endMs := in.EndAtMs
	if endMs <= 0 && strings.TrimSpace(in.EndDate) != "" {
		if parsed, pErr := parseTimeOrUnixMs(0, in.EndDate); pErr == nil {
			if len(strings.TrimSpace(in.EndDate)) == 10 {
				endMs = parsed + 86400_000
			} else {
				endMs = parsed
			}
		}
	}
	if endMs <= 0 {
		endMs = startMs + 7*86400_000
	}
	if startMs <= 0 || endMs <= startMs || endMs >= 253402300800000 || (!internalAgentRead(gctx) && endMs-startMs > (62*24*time.Hour).Milliseconds()) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "日程查询时间范围无效（最长允许 62 天窗口）")
	}

	_, allowedMap, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	filterAcc := strings.TrimSpace(in.AccountID)
	if filterAcc != "" {
		if _, ok := allowedMap[filterAcc]; !ok {
			return toolOutcome{Summary: "查询了未授权邮箱的日程"}, apperr.New(apperr.CodeMcpForbidden, "指定邮箱不在密钥允许范围内")
		}
	}

	pageKey := fmt.Sprintf("events:%d:%d:%s", startMs, endMs, filterAcc)
	after, limit, err := in.resolve(pageKey)
	if err != nil {
		return toolOutcome{}, err
	}
	if in.PageSize == 0 {
		limit = 500
	}
	ids := make([]string, 0, len(allowedMap))
	for id := range allowedMap {
		if filterAcc == "" || filterAcc == id {
			ids = append(ids, id)
		}
	}
	accountsJSON, err := json.Marshal(ids)
	if err != nil {
		return toolOutcome{}, err
	}
	rows, err := gctx.Session.DB.QueryContext(gctx.context(), `
		SELECT e.uid, e.account_id, COALESCE(e.message_id,''), e.title, e.start_at, e.end_at, e.is_all_day,
		       e.timezone, e.organizer_name, e.organizer_email, e.location, e.meeting_link, e.description,
		       e.rsvp_status, e.method, e.source, e.attendees_json, e.completed_at,
		       e.method<>'CANCEL' AND EXISTS(SELECT 1 FROM calendar_events other WHERE
		         NOT (other.uid=e.uid AND other.account_id=e.account_id) AND other.method<>'CANCEL'
		         AND other.account_id IN (SELECT value FROM json_each(?3))
		         AND other.rsvp_status IN ('accepted','tentative','organizer') AND other.is_all_day=e.is_all_day
		         AND other.start_at<e.end_at AND other.end_at>e.start_at)
		FROM calendar_events e
		WHERE e.start_at < ?1 AND e.end_at > ?2
		AND e.account_id IN (SELECT value FROM json_each(?3))
		ORDER BY e.start_at, e.account_id, e.uid LIMIT ?4 OFFSET ?5
	`, endMs, startMs, string(accountsJSON), limit+1, after)
	if err != nil {
		return toolOutcome{}, err
	}
	defer rows.Close()

	eventsList := make([]mcpCalendarEventDTO, 0)
	conflictCnt := 0
	nextCursor := ""
	for rows.Next() {
		if len(eventsList) == limit {
			nextCursor = encodeReadCursor(pageKey, after+int64(limit))
			break
		}
		var it mcpCalendarEventDTO
		var attJSON string
		if err := rows.Scan(
			&it.UID, &it.AccountID, &it.MessageID, &it.Title, &it.StartAtMs, &it.EndAtMs, &it.IsAllDay,
			&it.Timezone, &it.OrganizerName, &it.OrganizerEmail, &it.Location, &it.MeetingLink, &it.Description,
			&it.RSVP, &it.Method, &it.Source, &attJSON, &it.CompletedAtMs, &it.Conflict,
		); err != nil {
			return toolOutcome{}, err
		}
		if json.Unmarshal([]byte(attJSON), &it.Attendees) != nil || it.Attendees == nil {
			it.Attendees = []mailproto.CalendarAttendee{}
		}
		if it.Conflict {
			conflictCnt++
		}
		eventsList = append(eventsList, it)
	}
	if err := rows.Err(); err != nil {
		return toolOutcome{}, err
	}
	return toolOutcome{
		Data:    map[string]any{"events": eventsList, "nextCursor": nextCursor, "hasMore": nextCursor != "", "count": len(eventsList), "conflictCount": conflictCnt, "startAtMs": startMs, "endAtMs": endMs},
		Summary: fmt.Sprintf("查询本地日程 · %d 项（冲突 %d 项）", len(eventsList), conflictCnt),
	}, nil
}
