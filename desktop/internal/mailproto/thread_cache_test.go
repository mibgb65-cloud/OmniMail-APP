package mailproto

import (
	"testing"
	"time"

	"omnimail/internal/storage"
)

func TestThreadGroupingUsesCachedRFCIndex(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	if _, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('a1','Acc','A','me@example.com','imap','IMAP','imap','imap.example.com',993,'SSL/TLS','smtp.example.com',465,'SSL/TLS',1)`); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	tid, err := ResolveOrCreateThread(tx, ThreadMatchInput{
		AccountID: "a1", RFCMessageID: "root@example.test", Subject: "缓存会话",
		SenderEmail: "a@example.test", Participants: []string{"me@example.com"}, ReceivedAtMs: time.Now().UnixMilli(),
	}, "正文")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`INSERT INTO messages(id,account_id,thread_id,rfc_message_id,folder,sender_email,subject,snippet,sent_at,received_at)
		VALUES ('m1','a1',?,'root@example.test','inbox','a@example.test','缓存会话','正文',1,1)`, tid); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tx, err = db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	cached, err := ResolveOrCreateThread(tx, ThreadMatchInput{
		AccountID: "a1", RFCMessageID: "reply@example.test", References: []string{"<ROOT@example.test>"},
		Subject: "已改标题", SenderEmail: "b@example.test", ReceivedAtMs: time.Now().UnixMilli(),
		ThreadByRFC: map[string]string{"root@example.test": tid},
	}, "回复")
	if err != nil || cached != tid {
		t.Fatalf("缓存引用未命中会话: got=%q want=%q err=%v", cached, tid, err)
	}
}
