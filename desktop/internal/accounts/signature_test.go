package accounts

import (
	"strings"
	"testing"

	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func TestUpdateAccountSignatureHTMLSanitizesAndSyncsPlainText(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	vault, err := security.OpenVault("personal", dir)
	if err != nil {
		t.Fatal(err)
	}

	acc, err := Create(db, vault, ConnectRequest{
		Email:     "sig@example.com",
		Provider:  "imap",
		AuthMode:  "app-password",
		Secret:    "secret-123",
		ImapHost:  "imap.example.com",
		ImapPort:  993,
		SmtpHost:  "smtp.example.com",
		SmtpPort:  465,
		SkipProbe: true,
	})
	if err != nil {
		t.Fatalf("Create account failed: %v", err)
	}

	rawHTML := `<p><strong>张三</strong><script>alert(1)</script><br/><a href="https://omnimail.app">OmniMail</a></p>`
	updated, err := Update(db, vault, UpdateRequest{
		ID:            acc.ID,
		SignatureHTML: &rawHTML,
	})
	if err != nil {
		t.Fatalf("Update signatureHtml failed: %v", err)
	}
	if strings.Contains(updated.SignatureHTML, "<script") {
		t.Fatalf("expected script stripped, got %q", updated.SignatureHTML)
	}
	if !strings.Contains(updated.SignatureHTML, "<strong>张三</strong>") || !strings.Contains(updated.SignatureHTML, "https://omnimail.app") {
		t.Fatalf("expected safe html preserved, got %q", updated.SignatureHTML)
	}
	if !strings.Contains(updated.Signature, "张三") || !strings.Contains(updated.Signature, "OmniMail") {
		t.Fatalf("expected plain text fallback synced, got %q", updated.Signature)
	}

	empty := ""
	cleared, err := Update(db, vault, UpdateRequest{
		ID:            acc.ID,
		Signature:     &empty,
		SignatureHTML: &empty,
	})
	if err != nil {
		t.Fatalf("Clear signature failed: %v", err)
	}
	if cleared.Signature != "" || cleared.SignatureHTML != "" {
		t.Fatalf("expected cleared signatures, got plain=%q html=%q", cleared.Signature, cleared.SignatureHTML)
	}
}
