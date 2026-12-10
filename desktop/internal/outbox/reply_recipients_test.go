package outbox

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

func insertReplySourceMail(t *testing.T, sess *profilemgr.Session, id, accountID, senderName, senderEmail, rawHeaders string) {
	t.Helper()
	nowMs := time.Now().UnixMilli()
	_, err := sess.DB.Exec(`INSERT OR IGNORE INTO threads(id, account_id, subject, snippet, last_msg_at) VALUES (?, ?, 'Notice', 'Hi', ?)`, "thr-"+id, accountID, nowMs)
	if err != nil {
		t.Fatalf("insert thread: %v", err)
	}
	_, err = sess.DB.Exec(`
		INSERT INTO messages(id, account_id, thread_id, rfc_message_id, folder, sender_name, sender_email, to_json, cc_json, subject, snippet, body_text, raw_headers, sent_at, received_at)
		VALUES (?, ?, ?, ?, 'inbox', ?, ?, '[{"email":"work@company.com"}]', '[]', 'System Notice', 'Hi', 'Body', ?, ?, ?)
	`, id, accountID, "thr-"+id, id+"@source.test", senderName, senderEmail, rawHeaders, nowMs, nowMs)
	if err != nil {
		t.Fatalf("insert message: %v", err)
	}
}

func TestReplyDraftTargetResolutionAndFallback(t *testing.T) {
	sess := openTestOutboxSession(t)
	accs, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(accs) == 0 {
		t.Fatalf("list accounts: %v", err)
	}
	workAcc := accs[0]
	settings := config.LoadProfileSettings(sess.ProfileDir)

	insertReplySourceMail(t, sess, "m-bad-both", workAcc.ID, "System Bot", "noreply", "Reply-To: invalid-addr\r\n")
	insertReplySourceMail(t, sess, "m-bad-rt", workAcc.ID, "Alice", "alice@partner.com", "Reply-To: not-an-email\r\n")
	insertReplySourceMail(t, sess, "m-valid-rt", workAcc.ID, "NoReply", "noreply@partner.com", "Reply-To: Support Desk <support@partner.com>\r\n")

	dBad, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:          "reply",
		ReplyToMailID: "m-bad-both",
		Body:          "快速回复暂存正文",
	})
	if err != nil {
		t.Fatalf("CreateDraft m-bad-both: %v", err)
	}
	if len(dBad.To) != 0 {
		t.Fatalf("expected empty To when Reply-To and From are invalid, got %+v", dBad.To)
	}
	if !strings.Contains(dBad.Body, "快速回复暂存正文") {
		t.Fatalf("expected quick-reply body preserved, got %q", dBad.Body)
	}

	dFallback, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:          "reply",
		ReplyToMailID: "m-bad-rt",
	})
	if err != nil {
		t.Fatalf("CreateDraft m-bad-rt: %v", err)
	}
	if len(dFallback.To) != 1 || dFallback.To[0] != "Alice <alice@partner.com>" {
		t.Fatalf("expected fallback to valid From, got %+v", dFallback.To)
	}

	dReplyTo, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:          "reply",
		ReplyToMailID: "m-valid-rt",
	})
	if err != nil {
		t.Fatalf("CreateDraft m-valid-rt: %v", err)
	}
	if len(dReplyTo.To) != 1 || dReplyTo.To[0] != "Support Desk <support@partner.com>" {
		t.Fatalf("expected Reply-To preferred over From, got %+v", dReplyTo.To)
	}

	dOverride, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:          "reply",
		ReplyToMailID: "m-bad-both",
		PrefillTo:     []string{"manual@partner.com"},
		Body:          "带收件人切入完整回复",
	})
	if err != nil {
		t.Fatalf("CreateDraft with explicit PrefillTo: %v", err)
	}
	if len(dOverride.To) != 1 || dOverride.To[0] != "manual@partner.com" {
		t.Fatalf("expected explicit valid PrefillTo preserved, got %+v", dOverride.To)
	}
}

func TestSendDraftRejectsInvalidRecipientsBeforeEnqueue(t *testing.T) {
	sess := openTestOutboxSession(t)
	accs, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(accs) == 0 {
		t.Fatalf("list accounts: %v", err)
	}
	workAcc := accs[0]
	settings := config.LoadProfileSettings(sess.ProfileDir)
	sched := NewScheduler(oauth.NewTokenManager(), events.NewBus())
	t.Cleanup(func() { sched.asyncWG.Wait() })

	// 1. 传入内联无效收件人草稿：应同步失败，且不写入 drafts 与 outbox_jobs
	inlineDraft := ComposeDraftState{
		ID:        "draft-invalid-inline",
		Mode:      "reply",
		AccountID: workAcc.ID,
		To:        []string{"System <>", "noreply"},
		Subject:   "Re: Notice",
		Body:      "Hello",
	}
	if _, err := sched.SendDraft(sess, SendDraftRequest{Draft: &inlineDraft}); apperr.CodeOf(err) != apperr.CodeInvalidInput || !strings.Contains(err.Error(), "请至少填写一位有效收件人") {
		t.Fatalf("expected ERR_INVALID_INPUT for inline invalid draft, got %v", err)
	}
	if _, err := GetDraft(sess.DB, inlineDraft.ID); err == nil {
		t.Fatalf("expected invalid inline draft not to be persisted into drafts")
	}

	// 2. 已保存但无有效收件人的草稿：按 DraftID 发送也必须同步拦截，绝不创建 outbox_jobs 记录
	saved, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:      "new",
		AccountID: workAcc.ID,
		PrefillTo: []string{"not-an-email"},
		Subject:   "Broken",
		Body:      "Hello",
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}
	if _, err := sched.SendDraft(sess, SendDraftRequest{DraftID: saved.ID}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("expected ERR_INVALID_INPUT for saved invalid draft, got %v", err)
	}

	var jobCount int
	if err := sess.DB.QueryRow(`SELECT COUNT(*) FROM outbox_jobs`).Scan(&jobCount); err != nil {
		t.Fatalf("count outbox_jobs: %v", err)
	}
	if jobCount != 0 {
		t.Fatalf("expected 0 outbox_jobs created for invalid recipients, got %d", jobCount)
	}
}
