package search

import (
	"testing"

	"omnimail/internal/storage"
)

func TestListMessagesBatchOmitsBodiesAndSkipsNormalMailBlobRebuild(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	_, err = db.Exec(`
		INSERT INTO accounts (id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc-1','Main','Main','main@example.com','imap','IMAP','password','imap.example.com',993,'SSL/TLS','smtp.example.com',465,'SSL/TLS',1);
		INSERT INTO threads (id,account_id,subject,last_msg_at) VALUES ('th-1','acc-1','验证码与附件测试',1000);
		INSERT OR IGNORE INTO labels (id,name,color) VALUES ('lbl-work','工作','#2563eb');
		INSERT INTO messages (
			id,account_id,thread_id,folder,subject,sender_name,sender_email,
			snippet,body_text,body_html_sanitized,raw_headers,raw_blob_sha256,
			sent_at,received_at,has_attachments,security_json,otp_json,ai_summarized
		) VALUES (
			'msg-1','acc-1','th-1','inbox','验证码与附件测试','Sender','sender@example.com',
			'您的验证码是 849201','完整纯文本正文（不含 style 标签）','<p>完整 HTML 正文（不含 style 标签）</p>',
			'From: Sender <sender@example.com>\r\n','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
			1000,1000,1,'{"level":"warning","title":"DKIM 未对齐"}','{"code":"849201","source":"local","expiresAtUnixMs":9999999999999}',1
		);
		INSERT INTO message_labels (message_id,label_id) VALUES ('msg-1','lbl-work');
		INSERT INTO attachments (id,message_id,filename,ext,mime_type,size_bytes,kind,is_inline,status)
		VALUES ('att-1','msg-1','invoice.pdf','pdf','application/pdf',4096,'pdf',0,'metadata');
	`)
	if err != nil {
		t.Fatalf("seed batch test rows: %v", err)
	}

	// 1. ListMessages 批量加载标签、附件、OTP 与安全徽章，但不传输完整 HTML 或原始邮件头
	page, err := ListMessages(db, MailSearchQuery{Folder: "inbox", Limit: 20}, true)
	if err != nil {
		t.Fatalf("ListMessages failed: %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("expected 1 list item, got %d", len(page.Items))
	}
	item := page.Items[0]
	if len(item.Labels) != 1 || item.Labels[0] != "lbl-work" {
		t.Fatalf("expected batched label lbl-work, got %+v", item.Labels)
	}
	if len(item.Attachments) != 1 || item.Attachments[0].Name != "invoice.pdf" {
		t.Fatalf("expected batched attachment invoice.pdf, got %+v", item.Attachments)
	}
	if item.Otp == nil || item.Otp.Code != "849201" || !item.AiSummarized {
		t.Fatalf("expected OTP and AiSummarized on list item, got otp=%+v ai=%v", item.Otp, item.AiSummarized)
	}
	if item.SecurityWarning == nil || item.SecurityWarning.Level != "warning" {
		t.Fatalf("expected security warning parsed in list item, got %+v", item.SecurityWarning)
	}
	if item.RawHeaders != "" || len(item.Messages) != 1 || item.Messages[0].BodyHTML != "" {
		t.Fatalf("expected list item to omit RawHeaders and BodyHTML, got headers=%q bodyHtml=%q", item.RawHeaders, item.Messages[0].BodyHTML)
	}

	// 2. 普通无 <style> 邮件不应被误判为需要解压 .eml.zst 重建
	if needsLegacyHTMLBlobRebuild(`<p>完整 HTML 正文（不含 style 标签）</p>`) {
		t.Fatal("normal HTML without <style> must NOT trigger legacy blob rebuild")
	}
	if !needsLegacyHTMLBlobRebuild(`<div style="background-image: none">legacy</div>`) {
		t.Fatal("stripped legacy background-image: none without data-omnimail-bg should trigger rebuild")
	}
	if needsLegacyHTMLBlobRebuild(`<div data-omnimail-bg="https://a.com/bg.png" style="background-image: none">patched</div>`) {
		t.Fatal("already migrated data-omnimail-bg HTML must NOT re-trigger rebuild")
	}

	// 3. GetMessageItem 正常返回完整 HTML 与原始邮件头
	detail, err := GetMessageItem(db, "msg-1", true, true)
	if err != nil {
		t.Fatalf("GetMessageItem failed: %v", err)
	}
	if detail.Messages[0].BodyHTML != `<p>完整 HTML 正文（不含 style 标签）</p>` || detail.RawHeaders == "" {
		t.Fatalf("expected full detail HTML and headers, got html=%q headers=%q", detail.Messages[0].BodyHTML, detail.RawHeaders)
	}
}
