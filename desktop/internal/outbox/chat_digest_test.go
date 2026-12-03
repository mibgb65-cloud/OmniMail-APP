package outbox

import (
	"database/sql"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/mailsignal"
)

func TestDraftAndQueuedMessageMaintainChatDigest(t *testing.T) {
	sess := openTestOutboxSession(t)
	accs, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(accs) == 0 {
		t.Fatalf("测试发件账户不可用：%v", err)
	}
	draft := ComposeDraftState{
		ID: "digest-draft", Mode: "new", AccountID: accs[0].ID,
		To: []string{"recipient@example.test"}, Subject: "摘要测试", Body: "初稿",
	}
	draft, err = SaveDraft(sess.DB, draft)
	if err != nil {
		t.Fatal(err)
	}
	assertOutboxChatDigest(t, sess.DB, DraftMessageID(draft.ID), "初稿", false)
	draft.Body, draft.BodyHTML = "定稿", "<table><tr><td>定稿</td></tr></table>"
	draft, err = SaveDraft(sess.DB, draft)
	if err != nil {
		t.Fatal(err)
	}
	assertOutboxChatDigest(t, sess.DB, DraftMessageID(draft.ID), "定稿", true)
	job, err := NewScheduler(nil, nil).SendDraft(sess, SendDraftRequest{DraftID: draft.ID, Draft: &draft})
	if err != nil {
		t.Fatal(err)
	}
	assertOutboxChatDigest(t, sess.DB, job.MessageID, "定稿", true)
}

func assertOutboxChatDigest(t *testing.T, db *sql.DB, id, preview string, rich bool) {
	t.Helper()
	var got string
	var gotRich bool
	var version int
	if err := db.QueryRow(`SELECT chat_preview,rich_layout,digest_ver FROM message_chat_digest WHERE message_id=?`, id).
		Scan(&got, &gotRich, &version); err != nil || got != preview || gotRich != rich || version != mailsignal.DigestVersion {
		t.Fatalf("摘要为 (%q,%t,%d)，期望 (%q,%t,%d)，错误：%v", got, gotRich, version, preview, rich, mailsignal.DigestVersion, err)
	}
}
