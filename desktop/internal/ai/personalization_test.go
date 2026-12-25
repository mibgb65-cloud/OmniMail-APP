package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

func TestPersonalizedRequestsAndScope(t *testing.T) {
	sess, settings := setupMailActions(t)
	requests := make(chan []ChatMessage, 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []ChatMessage }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			t.Error("模型请求格式异常")
			http.Error(w, "invalid", 400)
			return
		}
		requests <- req.Messages
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", `{"draftReply":"草稿内容","summary":"摘要内容"}`)
	}))
	defer server.Close()
	settings.AiPersonalMemory = "先说结论 user@example.org"
	settings.AiBaseURL = server.URL
	saveActionSettings(t, sess, settings)
	bus := events.NewBus()
	done := make(chan bool, 1)
	bus.Subscribe(func(name string, payload any) {
		if name == events.AiDone || name == events.AiError {
			done <- name == events.AiDone
		}
	})
	gw := NewGateway(bus)
	check := func(memory, direction bool) string {
		t.Helper()
		select {
		case messages := <-requests:
			last := messages[len(messages)-1].Content
			if strings.Contains(messages[0].Content, "先说结论") || strings.Contains(last, "@") || strings.Contains(last, "13800000000") ||
				strings.Contains(last, "先说结论") != memory || strings.Contains(last, "婉拒邀请") != direction {
				t.Fatal("个人记忆、回复方向或敏感信息未按范围处理")
			}
			return last
		case <-time.After(2 * time.Second):
			t.Fatal("未收到请求")
		}
		return ""
	}
	ctx := t.Context()
	draft := MailDraftOptions{TargetLanguage: "original", Tone: "formal"}
	for _, invalid := range []string{strings.Repeat("文", 1001), "控制\x00字符", "-----BEGIN PRIVATE KEY-----"} {
		draft.Direction = invalid
		if _, err := gw.GenerateReplyDraft(ctx, sess, "mail-a", true, draft); apperr.CodeOf(err) != apperr.CodeInvalidInput {
			t.Fatal("回复方向应在请求前校验")
		}
	}
	for _, direction := range []string{"婉拒邀请 13800000000", "  \n "} {
		draft.Direction = direction
		if _, err := gw.GenerateReplyDraft(ctx, sess, "mail-a", true, draft); err != nil {
			t.Fatal(err)
		}
		last := check(true, strings.TrimSpace(direction) != "")
		if !strings.Contains(last, "[REDACTED_EMAIL]") {
			t.Fatal("邮箱未脱敏")
		}
	}
	if _, err := gw.SummarizeMail(ctx, sess, "mail-a", false, false, MailSummaryOptions{AutoTriggered: true}); err != nil {
		t.Fatal(err)
	}
	check(false, false)
	for _, action := range []string{"draft", "polish", "translate_en", "translate_zh", "analysis", "chat"} {
		var err error
		if action == "analysis" || action == "chat" {
			_, err = gw.AskMailStream(sess, AskMailRequest{MailID: "mail-a", Question: "确认时间", AnalysisOnly: action == "analysis", ConsentConfirmed: true})
		} else {
			_, err = gw.AssistComposeStream(sess, ComposeAssistRequest{Action: action, Body: "您好", ConsentConfirmed: true})
		}
		if err != nil {
			t.Fatal(err)
		}
		select {
		case ok := <-done:
			if !ok {
				t.Fatalf("请求 %s 失败", action)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("未完成流式请求")
		}
		check(!strings.HasPrefix(action, "translate"), false)
	}
	var raw string
	if err := sess.DB.QueryRow(`SELECT insight_json || chat_turns_json FROM ai_insights WHERE message_id='mail-a'`).Scan(&raw); err != nil || strings.Contains(raw, "婉拒邀请") || strings.Contains(raw, "先说结论") {
		t.Fatal("缓存额外存储了方向或偏好原文")
	}
}
