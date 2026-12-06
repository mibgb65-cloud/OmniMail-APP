package outbox

import (
	"strings"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
)

func TestCreateDraftPrefillsMailtoRecipientsSubjectBodyAndSignature(t *testing.T) {
	sess := openTestOutboxSession(t)
	accs, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(accs) == 0 {
		t.Fatalf("list accounts: %v", err)
	}
	_, err = sess.DB.Exec(`UPDATE accounts SET signature = ? WHERE id = ?`, "Best regards,\nOmni Team", accs[0].ID)
	if err != nil {
		t.Fatalf("set signature: %v", err)
	}

	settings := config.LoadProfileSettings(sess.ProfileDir)
	settings.DefaultSendAccountID = accs[0].ID
	settings.AutoAppendSignature = true

	draft, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:       "new",
		PrefillTo:  []string{"hello@suyoua.com"},
		PrefillCc:  []string{"cc@suyoua.com"},
		PrefillBcc: []string{"bcc@suyoua.com"},
		Subject:    "官网反馈：Safari 写信测试",
		Body:       "你好，这是一封来自 Safari mailto 的测试信。",
	})
	if err != nil {
		t.Fatalf("CreateDraft prefill failed: %v", err)
	}
	if len(draft.To) != 1 || draft.To[0] != "hello@suyoua.com" {
		t.Fatalf("unexpected To: %+v", draft.To)
	}
	if len(draft.Cc) != 1 || draft.Cc[0] != "cc@suyoua.com" {
		t.Fatalf("unexpected Cc: %+v", draft.Cc)
	}
	if len(draft.Bcc) != 1 || draft.Bcc[0] != "bcc@suyoua.com" {
		t.Fatalf("unexpected Bcc: %+v", draft.Bcc)
	}
	if !draft.ShowCcBcc {
		t.Fatal("expected ShowCcBcc=true when Cc/Bcc prefilled")
	}
	if draft.Subject != "官网反馈：Safari 写信测试" {
		t.Fatalf("unexpected Subject: %q", draft.Subject)
	}
	if !strings.HasPrefix(draft.Body, "你好，这是一封来自 Safari mailto 的测试信。") || !strings.Contains(draft.Body, "Omni Team") {
		t.Fatalf("expected prefilled body + appended signature, got %q", draft.Body)
	}

	loaded, err := GetDraft(sess.DB, draft.ID)
	if err != nil {
		t.Fatalf("GetDraft failed: %v", err)
	}
	if !loaded.ShowCcBcc || len(loaded.Cc) != 1 || len(loaded.Bcc) != 1 || loaded.Subject != draft.Subject {
		t.Fatalf("persisted draft mismatch: %+v", loaded)
	}
}
