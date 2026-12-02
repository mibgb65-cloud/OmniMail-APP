package chatview

import (
	"testing"

	"omnimail/internal/storage"
)

func TestChatBubbleOutboxMetadataAndDraftAttachmentFallback(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer storage.CheckpointAndClose(db)

	stmts := []string{
		`INSERT INTO accounts (
			id, name, short_tag, email, provider, provider_label, auth_mode,
			imap_host, imap_port, imap_security, smtp_host, smtp_port, smtp_security, created_at
		) VALUES ('acc-1', 'Work', '工作', 'me@omnimail.dev', 'gmail', 'Gmail', 'oauth',
			'imap.gmail.com', 993, 'tls', 'smtp.gmail.com', 465, 'tls', 1000)`,
		`INSERT INTO drafts (
			id, account_id, mode, to_json, cc_json, bcc_json, subject, body_text, body_html, attachments_json, scheduled_at, updated_at
		) VALUES (
			'draft-chat-1', 'acc-1', 'reply', '["linzhe@acme.io"]', '[]', '[]',
			'Re: 评审方案', '请查收最新方案附件', '',
			'[{"id":"att-d1","name":"OmniMail方案.pdf","sizeText":"3.2 MB","sizeBytes":3355443,"status":"ready"}]',
			0, 2000
		)`,
		`INSERT INTO threads (id, account_id, subject, last_msg_at) VALUES ('thr-o1', 'acc-1', 'Re: 评审方案', 2500)`,
		`INSERT INTO messages (
			id, account_id, thread_id, rfc_message_id, folder, sender_name, sender_email,
			to_json, cc_json, subject, snippet, body_text, sent_at, received_at, is_unread
		) VALUES (
			'outmsg-job-1', 'acc-1', 'thr-o1', 'rfc-o1', 'outbox', '我', 'me@omnimail.dev',
			'[{"name":"林哲","email":"linzhe@acme.io"}]', '[]', 'Re: 评审方案', '请查收最新方案附件',
			'请查收最新方案附件', 2500, 2500, 0
		)`,
		`INSERT INTO outbox_jobs (
			id, account_id, draft_id, message_id, rfc_message_id, envelope_json, raw_mime_sha256,
			state, not_before_at, retry_count, max_retries, last_error, created_at, updated_at
		) VALUES (
			'job-1', 'acc-1', 'draft-chat-1', 'outmsg-job-1', 'rfc-o1', '{}', 'sha-1',
			'failed', 999000, 3, 5, 'SMTP 535 认证失败', 2500, 2600
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("seed sql failed: %v", err)
		}
	}

	detail, err := GetConversationDetail(db, "email:linzhe@acme.io", nil, true)
	if err != nil {
		t.Fatalf("GetConversationDetail: %v", err)
	}
	if len(detail.Messages) != 1 {
		t.Fatalf("expected 1 bubble, got %d", len(detail.Messages))
	}
	b := detail.Messages[0]
	if b.OutboxJobID != "job-1" || b.OutboxState != "failed" || b.OutboxNotBeforeMs != 999000 || b.OutboxError != "SMTP 535 认证失败" {
		t.Fatalf("unexpected outbox metadata: %+v", b)
	}
	if len(b.Attachments) != 1 || b.Attachments[0].Name != "OmniMail方案.pdf" {
		t.Fatalf("expected queued draft attachment fallback, got %+v", b.Attachments)
	}
}
