package syncer

import (
	"errors"
	"testing"
	"time"

	"omnimail/internal/mailproto"
)

func TestJMAPSentMirrorRecomputesDigestFromStoredMessage(t *testing.T) {
	db := unreadFixture(t, 0)
	if _, err := db.Exec(`INSERT INTO messages
		(id,account_id,thread_id,folder,rfc_message_id,sender_email,snippet,body_text,sent_at,received_at)
		VALUES ('mirror','a','th','sent','mirror@example.test','alice@example.test','本地摘要','本地正文',1,1);
		INSERT INTO outbox_jobs(id,account_id,message_id,rfc_message_id,envelope_json,raw_mime_sha256,state,not_before_at,created_at,updated_at)
		VALUES ('job','a','mirror','mirror@example.test','{}','test','sent',1,1,1);
		INSERT INTO message_chat_digest(message_id,chat_preview) VALUES ('mirror','旧摘要');`); err != nil {
		t.Fatal(err)
	}
	var updated string
	in := IngestInput{
		AccountID: "a", Folder: "sent", RemoteMsgID: "remote", ReceivedAt: time.Now(),
		Parsed: &mailproto.ParsedEmail{
			RFCMessageID: "mirror@example.test", BodyText: "服务端正文",
			BodyHTML: `<table><tr><td>服务端正文</td></tr></table>`,
			Sender:   mailproto.EmailAddress{Email: "noreply@example.test"},
		},
		onUpdated: func(id string) { updated = id },
	}
	id, created, err := IngestMessage(db, nil, nil, in)
	if err != nil || created || id != "mirror" || updated != id {
		t.Fatalf("镜像绑定或变更记录错误：id=%q, created=%t, updated=%q, err=%v", id, created, updated, err)
	}
	var preview string
	var automated, rich bool
	if err := db.QueryRow(`SELECT chat_preview,is_automated,rich_layout FROM message_chat_digest WHERE message_id=?`, id).
		Scan(&preview, &automated, &rich); err != nil || preview != "本地正文" || automated || !rich {
		t.Fatalf("镜像摘要与落库字段不符：preview=%q automated=%t rich=%t err=%v", preview, automated, rich, err)
	}
	updated = ""
	if _, created, err := IngestMessage(db, nil, nil, in); err != nil || created || updated != "" {
		t.Fatalf("重复入库不应产生新增或更新：created=%t updated=%q err=%v", created, updated, err)
	}
}

func TestJMAPSentMirrorRefusesStaleDigest(t *testing.T) {
	db := unreadFixture(t, 0)
	if _, err := db.Exec(`INSERT INTO messages
		(id,account_id,thread_id,folder,rfc_message_id,body_text,sent_at,received_at)
		VALUES ('mirror','a','th','sent','mirror@example.test','旧正文',1,1);
		INSERT INTO outbox_jobs(id,account_id,message_id,rfc_message_id,envelope_json,raw_mime_sha256,state,not_before_at,created_at,updated_at)
		VALUES ('job','a','mirror','mirror@example.test','{}','test','sent',1,1,1);`); err != nil {
		t.Fatal(err)
	}
	in := IngestInput{AccountID: "a", Folder: "sent", RemoteMsgID: "remote"}
	const html = "<p>远程正文</p>"
	snapshot, err := prepareJMAPMirrorDigest(db, in, "mirror@example.test", html)
	if err != nil || snapshot == nil {
		t.Fatalf("准备镜像摘要失败：%v", err)
	}
	if _, err := db.Exec(`UPDATE messages SET body_text='新正文' WHERE id='mirror'`); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	id, bound, err := matchJMAPIngestedMessage(tx, in, "mirror@example.test")
	if err != nil || !bound || id != "mirror" {
		t.Fatalf("绑定镜像失败：%v", err)
	}
	if err := fillJMAPSentMirror(tx, id, in, nil, html, nil, 1, snapshot); !errors.Is(err, errJMAPMirrorChanged) {
		t.Fatalf("过期快照未被拒绝：%v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var remoteID string
	if err := db.QueryRow(`SELECT remote_msg_id FROM messages WHERE id='mirror'`).Scan(&remoteID); err != nil || remoteID != "" {
		t.Fatalf("快照失效后不应留下绑定：%q，%v", remoteID, err)
	}
}
