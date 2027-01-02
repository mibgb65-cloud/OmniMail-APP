package syncer

import (
	"omnimail/internal/mailproto"
	"testing"
)

func TestRewrittenSentMirror(t *testing.T) {
	db := unreadFixture(t, 0)
	_, err := db.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,rfc_message_id,sender_email,subject,sent_at,received_at)
 VALUES ('mirror','a','th','sent','original@example.test','alice@example.test','自动回复',1,1);
 INSERT INTO outbox_jobs(id,account_id,message_id,rfc_message_id,envelope_json,raw_mime_sha256,state,not_before_at,created_at,updated_at)
 VALUES ('job','a','mirror','original@example.test','{}','test','sent',1,1,1);`)
	if err != nil {
		t.Fatal(err)
	}
	in := IngestInput{AccountID: "a", Folder: "inbox", RemoteMailboxID: "a:sent", RemoteUID: 99,
		Parsed: &mailproto.ParsedEmail{RFCMessageID: "changed@example.test", RawHeaders: "X-OQ-MSGID: <original@example.test>\r\n", Sender: mailproto.EmailAddress{Email: "alice@example.test"}, Subject: "自动回复"}}
	if id, err := rewrittenSentMirror(db, in, in.Parsed.RFCMessageID); err != nil || id != "" {
		t.Fatal(id, err)
	}
	in.Folder = "sent"
	for range 2 {
		if id, created, err := IngestMessage(db, nil, nil, in); err != nil || created || id != "mirror" {
			t.Fatal(id, created, err)
		}
	}
	var id string
	if err = db.QueryRow("SELECT rfc_message_id FROM messages WHERE id='mirror'").Scan(&id); err != nil || id != in.Parsed.RFCMessageID {
		t.Fatal(id, err)
	}
}
