package search

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestManyRecipientsToCcBccPreservedAcrossListAndDetail(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	_, err = db.Exec(`
		INSERT INTO accounts (id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc-1','Work','W','owner@example.com','imap','IMAP','password','imap.example.com',993,'SSL/TLS','smtp.example.com',465,'SSL/TLS',1);
		INSERT INTO threads (id,account_id,subject,last_msg_at)
		VALUES ('th-many','acc-1','All-Hands Broadcast',3000);
	`)
	if err != nil {
		t.Fatal(err)
	}

	toAddrs := make([]mailproto.EmailAddress, 0, 120)
	toRawLines := make([]string, 0, 120)
	for i := 1; i <= 120; i++ {
		name := fmt.Sprintf("Member %03d", i)
		if i == 2 {
			name = "Doe, John"
		}
		email := fmt.Sprintf("member%03d@corp.example.com", i)
		toAddrs = append(toAddrs, mailproto.EmailAddress{Name: name, Email: email})
		toRawLines = append(toRawLines, fmt.Sprintf("%q <%s>", name, email))
	}
	ccAddrs := make([]mailproto.EmailAddress, 0, 35)
	for i := 1; i <= 35; i++ {
		ccAddrs = append(ccAddrs, mailproto.EmailAddress{
			Name:  fmt.Sprintf("CC Lead %02d", i),
			Email: fmt.Sprintf("cc%02d@corp.example.com", i),
		})
	}
	bccAddrs := make([]mailproto.EmailAddress, 0, 18)
	for i := 1; i <= 18; i++ {
		bccAddrs = append(bccAddrs, mailproto.EmailAddress{
			Name:  fmt.Sprintf("Audit %02d", i),
			Email: fmt.Sprintf("audit%02d@corp.example.com", i),
		})
	}

	rawEML := fmt.Sprintf(
		"From: Sender <owner@example.com>\r\nTo: %s\r\nBcc: \"Secret, Ops\" <ops@corp.example.com>, sec2@corp.example.com\r\nSubject: Raw Header Fold Test\r\n\r\nBody\r\n",
		strings.Join(toRawLines, ",\r\n "),
	)
	parsed, err := mailproto.ParseRawMessage([]byte(rawEML))
	if err != nil {
		t.Fatalf("ParseRawMessage failed: %v", err)
	}
	if len(parsed.To) != 120 {
		t.Fatalf("expected 120 parsed To recipients, got %d", len(parsed.To))
	}
	if len(parsed.Bcc) != 2 || parsed.Bcc[0].Name != "Secret, Ops" {
		t.Fatalf("expected 2 parsed Bcc recipients with comma name preserved, got %+v", parsed.Bcc)
	}

	toJ, _ := json.Marshal(toAddrs)
	ccJ, _ := json.Marshal(ccAddrs)
	bccJ, _ := json.Marshal(bccAddrs)

	_, err = db.Exec(`
		INSERT INTO messages (id,account_id,thread_id,folder,sender_name,sender_email,to_json,cc_json,bcc_json,subject,snippet,body_text,sent_at,received_at)
		VALUES ('msg-many','acc-1','th-many','sent','Owner','owner@example.com',?,?,?,'All-Hands Broadcast','Hello everyone','Hello everyone',3000,3000)
	`, string(toJ), string(ccJ), string(bccJ))
	if err != nil {
		t.Fatal(err)
	}

	detail, err := GetMessageItem(db, "msg-many", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail.Recipients, `"Doe, John" <member002@corp.example.com>`) {
		t.Fatalf("expected comma display name to be RFC-quoted, got: %s", detail.Recipients[:160])
	}
	if !strings.Contains(detail.Recipients, "member120@corp.example.com") {
		t.Fatalf("expected 120th To recipient preserved in detail DTO")
	}
	if !strings.Contains(detail.Cc, "cc35@corp.example.com") {
		t.Fatalf("expected 35th Cc recipient preserved in detail DTO")
	}
	if !strings.Contains(detail.Bcc, "audit18@corp.example.com") || detail.Messages[0].Bcc != detail.Bcc {
		t.Fatalf("expected all 18 Bcc recipients preserved in detail and thread DTO, got: %s", detail.Bcc)
	}

	page, err := ListMessages(db, MailSearchQuery{Folder: "sent", Limit: 20}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Bcc != detail.Bcc || page.Items[0].Recipients != detail.Recipients {
		t.Fatalf("expected list query to preserve identical To/Cc/Bcc recipients without truncation")
	}
}
