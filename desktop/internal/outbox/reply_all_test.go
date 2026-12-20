package outbox

import (
	"slices"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
)

func TestReplyAllDraftRecipients(t *testing.T) {
	sess := openTestOutboxSession(t)
	list, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(list) == 0 {
		t.Fatalf("accounts: %v", err)
	}
	account := list[0]
	_, err = sess.DB.Exec(`INSERT INTO threads(id, account_id, subject, snippet, last_msg_at)
		VALUES ('thread', ?, 'Subject', '', 1)`, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sess.DB.Exec(`INSERT INTO messages(id, account_id, thread_id, folder, sender_email,
		raw_headers, to_json, cc_json, bcc_json, subject, sent_at, received_at)
		VALUES ('original', ?, 'thread', 'inbox', 'sender@example.org', 'Reply-To: Team <team@example.org>',
		json_array(json_object('email', ?), json_object('email', 'user@example.org')),
		'[{"email":"TEAM@example.org"},{"name":"Alias","email":"user@example.org"},{"email":"copy@example.org"}]',
		'[{"email":"hidden@example.org"}]', 'Subject', 1, 1)`, account.ID, account.Email)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := CreateDraft(sess.DB, config.LoadProfileSettings(sess.ProfileDir), CreateDraftRequest{
		Mode:          "reply-all",
		ReplyToMailID: "original",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(draft.To, []string{"Team <team@example.org>", "user@example.org"}) ||
		!slices.Equal(draft.Cc, []string{"copy@example.org"}) || !draft.ShowCcBcc || len(draft.Bcc) != 0 {
		t.Fatal("回复所有应优先使用 Reply-To、排除自己和密送地址并跨收件人与抄送去重")
	}
}
