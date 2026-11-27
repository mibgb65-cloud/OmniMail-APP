package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func TestClassifySensitiveMail_NewsletterNotBlocked(t *testing.T) {
	sess, settings := setupMailActions(t)
	headers := "From: AgentNews <news@agentnews.example>\r\nList-Unsubscribe: <mailto:unsub@agentnews.example>, <https://agentnews.example/unsub>\r\nList-Id: <weekly.agentnews.example>\r\n"
	longDiscussion := strings.Join([]string{
		"AgentNews #39 — Browser Agents, Tool Auth, and Guardrails",
		"1. Autonomous agents should never scrape verification codes from user inboxes without explicit human consent.",
		"2. Several teams published RFC-8693 notes comparing OAuth device flows against legacy OTP workflows in 2026.",
		strings.Repeat("In production benchmarks, multi-step verification codes and passkeys require clear UI boundaries. ", 30),
	}, "\n\n")
	htmlBody := `<div data-otp-hook="none"><p>` + strings.ReplaceAll(longDiscussion, "\n\n", "</p><p>") + `</p></div>`

	cls := ClassifySensitiveMail("inbox", "AgentNews #39: Securing Browser Agents", longDiscussion, "Weekly digest on verification codes and OTP flows", headers, "", false)
	if cls.Tier != SensitiveNone || cls.Category != "" {
		t.Fatalf("expected SensitiveNone for AgentNews #39 newsletter, got %+v", cls)
	}
	clsNoHeader := ClassifySensitiveMail("inbox", "Engineering RFC: Auth Flows", "We discussed how verification codes and OTP prompts behave in 2026.", "", "", "", false)
	if clsNoHeader.Tier != SensitiveNone {
		t.Fatalf("expected conceptual OTP discussion without code digits to be SensitiveNone, got %+v", clsNoHeader)
	}

	if _, err := sess.DB.Exec(`UPDATE messages SET subject=?, body_text=?, body_html_sanitized=?, snippet=?, raw_headers=? WHERE id='mail-a'`,
		"AgentNews #39: Securing Browser Agents", longDiscussion, htmlBody, "Weekly digest on verification codes", headers); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ Messages []ChatMessage }
		_ = json.NewDecoder(r.Body).Decode(&payload)
		w.Header().Set("Content-Type", "text/event-stream")
		if len(payload.Messages) == 2 && strings.Contains(payload.Messages[0].Content, "邮件正文翻译器") {
			var segs []string
			_ = json.Unmarshal([]byte(payload.Messages[1].Content), &segs)
			out := make([]string, len(segs))
			for i, s := range segs {
				out[i] = "译：" + s
			}
			raw, _ := json.Marshal(map[string]any{"source": "en", "segments": out})
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", string(raw))
			return
		}
		reply := `{"summaryTitle":"AgentNews 第39期","summary":"本期讨论浏览器智能体与验证流程边界。","deadlines":[],"sourceLanguage":"en"}`
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", reply)
	}))
	defer server.Close()

	settings.AiBaseURL = server.URL
	settings.AiRequireConfirmEachTime = false
	settings.TranslationProvider = config.TranslationProviderAI
	saveActionSettings(t, sess, settings)

	if _, err := PrepareMailContext(t.Context(), sess.DB, settings, "mail-a", true, false); err != nil {
		t.Fatalf("PrepareMailContext unexpectedly blocked newsletter: %v", err)
	}
	gw := NewGateway(nil)
	if _, err := gw.SummarizeMail(t.Context(), sess, "mail-a", true, false, MailSummaryOptions{}); err != nil {
		t.Fatalf("SummarizeMail unexpectedly blocked newsletter: %v", err)
	}
	trRes, err := gw.TranslateMail(t.Context(), sess, TranslateMailRequest{
		MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000011",
		Source: "en", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
	})
	if err != nil || trRes.CompletedBatches == 0 {
		t.Fatalf("TranslateMail unexpectedly blocked newsletter: %v", err)
	}
}

func TestClassifySensitiveMail_HardBlockedCannotOverride(t *testing.T) {
	sess, settings := setupMailActions(t)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	settings.AiBaseURL = server.URL
	settings.AiRequireConfirmEachTime = false
	settings.TranslationProvider = config.TranslationProviderAI
	saveActionSettings(t, sess, settings)
	gw := NewGateway(nil)
	ctx := t.Context()

	cases := []struct {
		name, folder, body, securityJSON string
		blocked                          bool
	}{
		{name: "private_key", folder: "inbox", body: "Key:\n-----BEGIN OPENSSH PRIVATE KEY-----\nabc"},
		{name: "phishing_danger", folder: "inbox", body: "Hello", securityJSON: `{"level":"danger"}`},
		{name: "spam_folder", folder: "spam", body: "Hello"},
		{name: "trash_folder", folder: "trash", body: "Hello"},
		{name: "ai_blocked", folder: "inbox", body: "Hello", blocked: true},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := sess.DB.Exec(`UPDATE messages SET folder=?, subject='Notice', body_text=?, body_html_sanitized='', snippet='', security_json=?, ai_blocked=? WHERE id='mail-a'`,
				tc.folder, tc.body, tc.securityJSON, tc.blocked); err != nil {
				t.Fatal(err)
			}
			if _, err := gw.SummarizeMail(ctx, sess, "mail-a", true, true, MailSummaryOptions{AllowSensitiveOverride: true}); apperr.CodeOf(err) != apperr.CodeAiSensitiveBlocked {
				t.Fatalf("SummarizeMail must return ERR_AI_SENSITIVE_BLOCKED even with override: %v", err)
			}
			if _, err := gw.GenerateReplyDraft(ctx, sess, "mail-a", true, MailDraftOptions{TargetLanguage: "original", Tone: "formal", AllowSensitiveOverride: true}); apperr.CodeOf(err) != apperr.CodeAiSensitiveBlocked {
				t.Fatalf("GenerateReplyDraft must return ERR_AI_SENSITIVE_BLOCKED even with override: %v", err)
			}
			if _, err := gw.AskMailStream(sess, AskMailRequest{MailID: "mail-a", Question: "summary?", ConsentConfirmed: true, AllowSensitiveOverride: true}); apperr.CodeOf(err) != apperr.CodeAiSensitiveBlocked {
				t.Fatalf("AskMailStream must return ERR_AI_SENSITIVE_BLOCKED even with override: %v", err)
			}
			trReq := TranslateMailRequest{
				MailID: "mail-a", RequestID: fmt.Sprintf("00000000-0000-4000-8000-%012d", i+20),
				Source: "en", Target: "zh-CN", ConsentConfirmed: true, AllowSensitiveOverride: true,
			}
			if _, err := gw.TranslateMail(ctx, sess, trReq); apperr.CodeOf(err) != apperr.CodeAiSensitiveBlocked {
				t.Fatalf("TranslateMail must return ERR_AI_SENSITIVE_BLOCKED even with override: %v", err)
			}
		})
	}
	if calls.Load() != 0 {
		t.Fatalf("expected 0 external calls for hard-blocked mails, got %d", calls.Load())
	}
}
