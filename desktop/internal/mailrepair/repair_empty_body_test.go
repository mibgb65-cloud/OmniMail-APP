package mailrepair_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"omnimail/internal/mailrepair"
	"omnimail/internal/storage"
)

func TestLegacyMailRepairRecoversEmptyContentIDBodies(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	blobs := storage.NewBlobStore(dir)

	_, err = db.Exec(`
		INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc-1','Gmail','Gmail','u@gmail.com','gmail','Gmail','oauth','imap.gmail.com',993,'SSL/TLS','smtp.gmail.com',465,'SSL/TLS',1000);
		INSERT INTO threads(id,account_id,subject,snippet,last_msg_at,msg_count,unread_count)
		VALUES ('th-1','acc-1','Alibaba Cloud AI Website Builder','',1000,1,1);
	`)
	if err != nil {
		t.Fatal(err)
	}

	rawEML := strings.Join([]string{
		"From: Alibaba Cloud <newsletter@info.alibabacloud.com>",
		"Subject: Alibaba Cloud AI Website Builder",
		"MIME-Version: 1.0",
		`Content-Type: multipart/alternative; boundary="=-cidBound=="`,
		"",
		"--=-cidBound==",
		"Content-Type: text/plain; charset=utf-8",
		"Content-ID: <plain-uuid-1>",
		"Content-Transfer-Encoding: base64",
		"",
		base64.StdEncoding.EncodeToString([]byte("Build your website faster with 78% OFF.")),
		"--=-cidBound==",
		"Content-Type: text/html; charset=utf-8",
		"Content-ID: <html-uuid-2>",
		"Content-Transfer-Encoding: base64",
		"",
		base64.StdEncoding.EncodeToString([]byte(`<div><p>Build your website faster</p><img src="https://img.example.test/hero.png"></div>`)),
		"--=-cidBound--",
		"",
	}, "\r\n")
	sha, err := blobs.PutRawEML([]byte(rawEML))
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
		INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,to_json,cc_json,subject,snippet,body_text,body_html_sanitized,raw_headers,raw_blob_sha256,sent_at,received_at,has_remote_images)
		VALUES ('msg-cid','acc-1','th-1','inbox','Alibaba Cloud','newsletter@info.alibabacloud.com','[]','[]','Alibaba Cloud AI Website Builder','','','','',?,1000,1000,0);
		INSERT INTO messages_fts(message_id,subject,sender_name,sender_email,body_text,attachment_names)
		VALUES ('msg-cid','Alibaba Cloud AI Website Builder','Alibaba Cloud','newsletter@info.alibabacloud.com','','');
		INSERT INTO attachments(id,message_id,filename,ext,mime_type,size_bytes,kind,content_id,is_inline,status,last_access_at)
		VALUES ('att-wrong','msg-cid','attachment.bin','bin','text/html',42,'other','html-uuid-2',1,'remote',1000);
	`, sha)
	if err != nil {
		t.Fatal(err)
	}

	if err := mailrepair.MigrateLegacyMailData(db, blobs); err != nil {
		t.Fatal(err)
	}

	var bodyText, bodyHTML, snippet string
	var hasRemote int
	if err := db.QueryRow(`SELECT body_text, body_html_sanitized, snippet, has_remote_images FROM messages WHERE id='msg-cid'`).
		Scan(&bodyText, &bodyHTML, &snippet, &hasRemote); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bodyText, "78% OFF") || !strings.Contains(bodyHTML, "Build your website faster") {
		t.Fatalf("存量带 Content-ID 的空正文邮件未恢复: text=%q html=%q", bodyText, bodyHTML)
	}
	if !strings.Contains(snippet, "78% OFF") || hasRemote != 1 {
		t.Fatalf("摘要或外链图片标记未回填: snippet=%q hasRemote=%d", snippet, hasRemote)
	}
	var ftsBody string
	if err := db.QueryRow(`SELECT body_text FROM messages_fts WHERE message_id='msg-cid'`).Scan(&ftsBody); err != nil || !strings.Contains(ftsBody, "78% OFF") {
		t.Fatalf("FTS5 正文索引未回填: fts=%q err=%v", ftsBody, err)
	}
	var wrongAttCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM attachments WHERE message_id='msg-cid'`).Scan(&wrongAttCount); err != nil || wrongAttCount != 0 {
		t.Fatalf("早期误入库的 text/html 内联附件未清理: count=%d err=%v", wrongAttCount, err)
	}
}
