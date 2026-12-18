package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/apperr"
)

func TestCalendarExtractionIsGuardedAndCached(t *testing.T) {
	sess, settings := setupMailActions(t)
	at := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	if _, err := sess.DB.Exec(`UPDATE messages SET received_at=? WHERE id='mail-a'`, at.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req struct{ Messages []ChatMessage }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 ||
			!strings.Contains(req.Messages[0].Content, "2026-12-04T20:00:00+08:00") {
			t.Error("相对日期未使用收件时间及指定时区")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n",
			`{"event":{"title":"会议","start":"2026-12-08T14:00:00+08:00","end":"2026-12-08T15:00:00+08:00"}}`)
	}))
	defer server.Close()
	settings.AiBaseURL = server.URL
	saveActionSettings(t, sess, settings)
	gw := NewGateway(nil)
	if _, err := gw.ExtractCalendarSuggestion(t.Context(), sess, "mail-a", "Asia/Singapore", false); apperr.CodeOf(err) != apperr.CodeAiConsentRequired {
		t.Fatalf("未确认时不应调用模型：%v", err)
	}
	if calls.Load() != 0 {
		t.Fatal("用户确认前触发了模型请求")
	}
	if cached, err := gw.GetCachedCalendarSuggestion(t.Context(), sess, "mail-a", "Asia/Singapore"); err != nil || cached != nil || calls.Load() != 0 {
		t.Fatalf("被动缓存未命中应返回空结果，不请求模型: %v", err)
	}
	first, err := gw.ExtractCalendarSuggestion(t.Context(), sess, "mail-a", "Asia/Singapore", true)
	if err != nil || first == nil || first.Saved || first.Event.StartAtMs != time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC).UnixMilli() {
		t.Fatalf("提取结果不正确：%+v (%v)", first, err)
	}
	cached, err := gw.GetCachedCalendarSuggestion(t.Context(), sess, "mail-a", "Asia/Singapore")
	if err != nil || cached == nil || cached.Event != first.Event || calls.Load() != 1 {
		t.Fatalf("本地缓存不应重复调用模型：%+v (%v)", cached, err)
	}
	if _, err := sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='mail-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := gw.GetCachedCalendarSuggestion(t.Context(), sess, "mail-a", "Asia/Singapore"); apperr.CodeOf(err) != apperr.CodeAiSensitiveBlocked {
		t.Fatalf("被标记敏感的缓存应继续受到保护: %v", err)
	}
	var events int
	if err := sess.DB.QueryRow(`SELECT count(*) FROM calendar_events`).Scan(&events); err != nil || events != 0 {
		t.Fatalf("未经确认不能写日历：%d (%v)", events, err)
	}
}

func TestInvalidExtractedDatesAreRejected(t *testing.T) {
	for _, raw := range []ExtractedCalendarEvent{
		{Title: "坏日期", Start: "2026-02-30T09:00:00Z", End: "2026-03-01T09:00:00Z"},
		{Title: "缺少时区", Start: "2026-12-08T09:00:00", End: "2026-12-08T10:00:00"},
		{Title: "坏链接", Start: "2026-12-08", End: "2026-12-09", IsAllDay: true, MeetingLink: "file:///abc"},
	} {
		if _, err := normalizeCalendarSuggestion(raw, "UTC"); err == nil {
			t.Fatal("无效的模型输出未被拦截")
		}
	}
}
