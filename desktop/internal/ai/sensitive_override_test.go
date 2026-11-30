package ai

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
)

func TestClassifySensitiveMail_RealOTPSoftBlockedAndOverrideRedacts(t *testing.T) {
	sess, settings := setupMailActions(t)
	const otpLine = "Your sign-in verification code: 482910"
	const body = otpLine + "\nThis code expires in 10 minutes."
	if _, err := sess.DB.Exec(`UPDATE messages SET subject='Sign-in code 482910', body_text=?, body_html_sanitized=?, snippet=? WHERE id='mail-a'`,
		body, "<p>"+otpLine+"</p><p>This code expires in 10 minutes.</p>", otpLine); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var capturedBodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawBody, _ := io.ReadAll(r.Body)
		bodyStr := string(rawBody)
		mu.Lock()
		capturedBodies = append(capturedBodies, bodyStr)
		mu.Unlock()

		var payload struct{ Messages []ChatMessage }
		_ = json.Unmarshal(rawBody, &payload)
		w.Header().Set("Content-Type", "text/event-stream")
		sys := ""
		if len(payload.Messages) > 0 {
			sys = payload.Messages[0].Content
		}
		switch {
		case strings.Contains(sys, "邮件正文翻译器"):
			var segs []string
			_ = json.Unmarshal([]byte(payload.Messages[1].Content), &segs)
			out := make([]string, len(segs))
			for i, s := range segs {
				out[i] = "译：" + s
			}
			raw, _ := json.Marshal(map[string]any{"source": "en", "segments": out})
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", string(raw))
		case strings.Contains(sys, "summaryTitle"):
			reply := `{"summaryTitle":"登录验证码通知","summary":"这是一封一次性登录验证码通知，有效期10分钟。","deadlines":[],"sourceLanguage":"en"}`
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", reply)
		default:
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"有效期为 10 分钟。\"}}]}\n\ndata: [DONE]\n\n")
		}
	}))
	defer server.Close()

	// 使用本机 127.0.0.1 Ollama 端点验证：即使本机模型默认豁免普通脱敏，单封敏感放行也必须强制将验证码打码为 [REDACTED_CODE]
	settings.AiProvider = "ollama"
	settings.AiBaseURL = server.URL
	settings.AiIncludeSenderAndAttachments = true
	settings.AiRequireConfirmEachTime = false
	settings.TranslationProvider = config.TranslationProviderAI
	saveActionSettings(t, sess, settings)

	bus := events.NewBus()
	doneCh := make(chan error, 1)
	bus.Subscribe(func(name string, payload any) {
		if name == events.AiDone {
			doneCh <- nil
		} else if name == events.AiError {
			doneCh <- fmt.Errorf("ai error: %s", payload.(events.AiErrorPayload).Message)
		}
	})
	gw := NewGateway(bus)
	ctx := t.Context()

	if _, err := gw.SummarizeMail(ctx, sess, "mail-a", true, false, MailSummaryOptions{}); apperr.CodeOf(err) != apperr.CodeAiSensitiveSoftBlocked {
		t.Fatalf("expected default SummarizeMail to return ERR_AI_SENSITIVE_SOFT_BLOCKED, got %v", err)
	}
	if _, err := gw.SummarizeMail(ctx, sess, "mail-a", false, false, MailSummaryOptions{AutoTriggered: true, AllowSensitiveOverride: true}); apperr.CodeOf(err) != apperr.CodeAiSensitiveSoftBlocked {
		t.Fatalf("autoTriggered summary must NEVER bypass soft block even with AllowSensitiveOverride=true: %v", err)
	}
	trReq := TranslateMailRequest{
		MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000012",
		Source: "en", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
	}
	if _, err := gw.TranslateMail(ctx, sess, trReq); apperr.CodeOf(err) != apperr.CodeAiSensitiveSoftBlocked {
		t.Fatalf("expected default TranslateMail to return ERR_AI_SENSITIVE_SOFT_BLOCKED, got %v", err)
	}

	if _, err := gw.SummarizeMail(ctx, sess, "mail-a", true, true, MailSummaryOptions{AllowSensitiveOverride: true}); err != nil {
		t.Fatalf("manual SummarizeMail with AllowSensitiveOverride failed: %v", err)
	}
	if _, err := gw.AskMailStream(sess, AskMailRequest{
		RequestID: "aireq-00000000-0000-4000-8000-000000000012", MailID: "mail-a",
		Question: "验证码 482910 多久过期？", ConsentConfirmed: true, AllowSensitiveOverride: true,
	}); err != nil {
		t.Fatalf("AskMailStream with AllowSensitiveOverride failed: %v", err)
	}
	select {
	case err := <-doneCh:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for AskMailStream")
	}

	trReq.AllowSensitiveOverride = true
	trRes, err := gw.TranslateMail(ctx, sess, trReq)
	if err != nil {
		t.Fatalf("TranslateMail with AllowSensitiveOverride failed: %v", err)
	}
	if trRes.Segments[otpLine] == "" {
		t.Fatalf("expected original segment key %q to be preserved for DOM mapping, got %#v", otpLine, trRes.Segments)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(capturedBodies) != 3 {
		t.Fatalf("expected 3 outbound requests after override, got %d", len(capturedBodies))
	}
	for i, reqBody := range capturedBodies {
		if strings.Contains(reqBody, "482910") {
			t.Fatalf("request #%d leaked raw OTP 482910: %s", i+1, reqBody)
		}
		if !strings.Contains(reqBody, "[REDACTED_CODE]") {
			t.Fatalf("request #%d missing [REDACTED_CODE]: %s", i+1, reqBody)
		}
	}
}
