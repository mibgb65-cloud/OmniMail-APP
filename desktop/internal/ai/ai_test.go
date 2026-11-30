package ai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func TestPrivacyGuardFiveGatesAndGatewayCache(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	vault, err := security.OpenVault("ai-test", dir)
	if err != nil {
		t.Fatal(err)
	}
	nowMs := time.Now().UnixMilli()
	_, _ = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc-1','Work','工作','me@corp.com','imap','IMAP','password','imap.corp.com',993,'SSL/TLS','smtp.corp.com',465,'SSL/TLS',?)`, nowMs)
	_, _ = db.Exec(`INSERT INTO threads(id,account_id,subject,snippet,last_msg_at) VALUES ('t1','acc-1','Sub','Snip',?)`, nowMs)

	// 正常邮件（含银行卡与手机号用于测试 Gate 5 脱敏）
	_, _ = db.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at)
		VALUES ('m-ok','acc-1','t1','inbox','Alice','alice@secret.com','项目进度','请于周五前反馈。联系人手机 13912345678，卡号 6222021234567890123。',?,?)`, nowMs, nowMs)
	// 敏感验证码邮件（Gate 3）
	_, _ = db.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at)
		VALUES ('m-otp','acc-1','t1','inbox','Sec','sec@bank.com','您的登录一次性密码','验证码为 883920',?,?)`, nowMs, nowMs)
	if _, err := db.Exec(`INSERT INTO attachments(id,message_id,filename,preview_text)
		VALUES ('a-text','m-ok','local-only.txt','local-preview-marker')`); err != nil {
		t.Fatal(err)
	}

	settings := config.DefaultAppSettings()
	settings.AiEnabled = false
	if _, err := PrepareMailContext(t.Context(), db, settings, "m-ok", true, false); apperr.CodeOf(err) != apperr.CodeAiDisabled {
		t.Fatalf("Gate 1 failed: expected ERR_AI_DISABLED, got %v", err)
	}

	settings.AiEnabled = true
	settings.AiRequireConfirmEachTime = true
	if _, err := PrepareMailContext(t.Context(), db, settings, "m-otp", true, false); apperr.CodeOf(err) != apperr.CodeAiSensitiveSoftBlocked {
		t.Fatalf("Gate 3 failed: expected ERR_AI_SENSITIVE_SOFT_BLOCKED on OTP mail, got %v", err)
	}
	if _, err := PrepareMailContext(t.Context(), db, settings, "m-ok", false, false); apperr.CodeOf(err) != apperr.CodeAiConsentRequired {
		t.Fatalf("Gate 2 failed: expected ERR_AI_CONSENT_REQUIRED, got %v", err)
	}

	settings.AiProvider = "custom"
	settings.AiIncludeSenderAndAttachments = false
	ctxText, err := PrepareMailContext(t.Context(), db, settings, "m-ok", true, false)
	if err != nil {
		t.Fatalf("PrepareMailContext valid failed: %v", err)
	}
	if strings.Contains(ctxText, "alice@secret.com") || strings.Contains(ctxText, "Alice") {
		t.Fatalf("Gate 4 violation: sender leaked in strict mode: %s", ctxText)
	}
	if strings.Contains(ctxText, "13912345678") || strings.Contains(ctxText, "6222021234567890123") {
		t.Fatalf("Gate 5 violation: phone or bank card not redacted: %s", ctxText)
	}
	if strings.Contains(ctxText, "项目进度") {
		t.Fatal("strict mode included the mail subject")
	}
	settings.AiIncludeSenderAndAttachments = true
	ctxText, err = PrepareMailContext(t.Context(), db, settings, "m-ok", true, false)
	if err != nil || !strings.Contains(ctxText, "项目进度") || !strings.Contains(ctxText, "请于周五前反馈") {
		t.Fatalf("subject mode did not include subject and body: %v", err)
	}
	for _, forbidden := range []string{"Alice", "alice@secret.com", "local-only.txt", "local-preview-marker"} {
		if strings.Contains(ctxText, forbidden) {
			t.Fatalf("subject mode included excluded field %q", forbidden)
		}
	}

	// 验证 SSE 流式网关与 ai_insights 缓存命中（第二次零 HTTP 调用）
	var httpCalls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&httpCalls, 1)
		w.Header().Set("Content-Type", "text/event-stream")
		payload := `{"summaryTitle":"周五反馈进度","summary":"请在本周五前提交项目反馈。","deadlines":[{"label":"提交反馈","timeText":"本周五","urgent":true}],"sourceLanguage":"zh-CN"}`
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", payload)
	}))
	defer srv.Close()

	_ = vault.Set(config.AiVaultKey("custom", srv.URL), "sk-test-1234567890abcdef")
	settings.AiBaseURL = srv.URL
	settings.AiRequireConfirmEachTime = false
	_ = config.SaveProfileSettings(dir, settings)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sess := &profilemgr.Session{ProfileDir: dir, DB: db, Vault: vault, Ctx: ctx, Cancel: cancel}
	gw := NewGateway(events.NewBus())

	ins1, err := gw.SummarizeMail(t.Context(), sess, "m-ok", true, false, MailSummaryOptions{})
	if err != nil || ins1.SummaryTitle != "周五反馈进度" || atomic.LoadInt32(&httpCalls) != 1 {
		t.Fatalf("首次摘要失败：calls=%d, err=%v", httpCalls, err)
	}
	page, err := search.ListMessages(db, search.MailSearchQuery{Folder: "inbox"}, true)
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("读取邮件列表失败：%v", err)
	}
	for _, item := range page.Items {
		if item.AiSummarized != (item.ID == "m-ok") {
			t.Fatal("邮件列表仅应为成功完成摘要的邮件返回标记")
		}
	}
	ins2, err := gw.SummarizeMail(t.Context(), sess, "m-ok", true, false, MailSummaryOptions{})
	if err != nil || !ins2.Cached || atomic.LoadInt32(&httpCalls) != 1 {
		t.Fatalf("二次打开应命中 SQLite 且无新增请求：cached=%v calls=%d err=%v", ins2.Cached, httpCalls, err)
	}
}
