package outbox

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
)

func TestCreateDraftInjectsRichHTMLSignatureAndPlainFallback(t *testing.T) {
	sess := openTestOutboxSession(t)
	accs, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(accs) == 0 {
		t.Fatalf("list accounts: %v", err)
	}
	rawHTML := `<table border="0"><tr><td><strong style="color:#2563eb">OmniMail</strong><script>alert(1)</script><br/><a href="https://omnimail.app">官网</a></td></tr></table>`
	if _, err := accounts.Update(sess.DB, sess.Vault, accounts.UpdateRequest{
		ID:            accs[0].ID,
		SignatureHTML: &rawHTML,
	}); err != nil {
		t.Fatalf("update signatureHtml: %v", err)
	}

	settings := config.LoadProfileSettings(sess.ProfileDir)
	settings.DefaultSendAccountID = accs[0].ID
	settings.AutoAppendSignature = true

	draft, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:    "new",
		Subject: "富文本签名测试",
		Body:    "你好，请查收附件。",
	})
	if err != nil {
		t.Fatalf("CreateDraft failed: %v", err)
	}
	if !strings.Contains(draft.BodyHTML, `data-omnimail-signature="1"`) {
		t.Fatalf("expected signature wrapper in BodyHTML, got %q", draft.BodyHTML)
	}
	if !strings.Contains(draft.BodyHTML, `color:#2563eb`) && !strings.Contains(draft.BodyHTML, `color: #2563eb`) {
		t.Fatalf("expected inline color style in BodyHTML, got %q", draft.BodyHTML)
	}
	if !strings.Contains(draft.BodyHTML, "<table") || !strings.Contains(draft.BodyHTML, "https://omnimail.app") {
		t.Fatalf("expected html signature table/link in BodyHTML, got %q", draft.BodyHTML)
	}
	if strings.Contains(draft.BodyHTML, "<script") {
		t.Fatalf("expected script sanitized out, got %q", draft.BodyHTML)
	}
	if !strings.Contains(draft.Body, "你好，请查收附件。") || !strings.Contains(draft.Body, "OmniMail") {
		t.Fatalf("expected plain text body + signature fallback, got %q", draft.Body)
	}
}

func TestCreateForwardDraftPlacesSignatureBeforeQuotedMessage(t *testing.T) {
	sess := openTestOutboxSession(t)
	accs, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(accs) == 0 {
		t.Fatalf("list accounts: %v", err)
	}
	rawHTML := `<p><b>签名块</b></p>`
	if _, err := accounts.Update(sess.DB, sess.Vault, accounts.UpdateRequest{
		ID:            accs[0].ID,
		SignatureHTML: &rawHTML,
	}); err != nil {
		t.Fatalf("update signatureHtml: %v", err)
	}

	nowMs := time.Now().UnixMilli()
	if _, err := sess.DB.Exec(`INSERT INTO threads(id, account_id, subject, snippet, last_msg_at) VALUES ('thr-orig', ?, '原主题', '原摘要', ?)`, accs[0].ID, nowMs); err != nil {
		t.Fatalf("insert thread: %v", err)
	}
	if _, err := sess.DB.Exec(`
		INSERT INTO messages(id, account_id, thread_id, folder, sender_name, sender_email, subject, snippet, body_text, sent_at, received_at)
		VALUES ('msg-orig', ?, 'thr-orig', 'inbox', 'Alice', 'alice@example.com', '原主题', '原摘要', '原始正文内容', ?, ?)
	`, accs[0].ID, nowMs, nowMs); err != nil {
		t.Fatalf("insert message: %v", err)
	}

	settings := config.LoadProfileSettings(sess.ProfileDir)
	settings.AutoAppendSignature = true

	draft, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:          "forward",
		ReplyToMailID: "msg-orig",
	})
	if err != nil {
		t.Fatalf("CreateDraft forward failed: %v", err)
	}
	sigIdx := strings.Index(draft.BodyHTML, `data-omnimail-signature="1"`)
	quoteIdx := strings.Index(draft.BodyHTML, "--- 原始邮件 ---")
	if sigIdx < 0 || quoteIdx < 0 || sigIdx >= quoteIdx {
		t.Fatalf("expected signature before quoted message in BodyHTML, got %q", draft.BodyHTML)
	}
	plainSigIdx := strings.Index(draft.Body, "签名块")
	plainQuoteIdx := strings.Index(draft.Body, "--- 原始邮件 ---")
	if plainSigIdx < 0 || plainQuoteIdx < 0 || plainSigIdx >= plainQuoteIdx {
		t.Fatalf("expected signature before quoted message in Body, got %q", draft.Body)
	}
}
