package chatview

import (
	"testing"

	"omnimail/internal/storage"
)

func TestConversationHistoryCompletenessAndPeerEmails(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer storage.CheckpointAndClose(db)

	seed := []string{
		`INSERT INTO accounts (
			id, name, short_tag, email, provider, provider_label, auth_mode,
			imap_host, imap_port, imap_security, smtp_host, smtp_port, smtp_security, created_at
		) VALUES ('acc-1', 'Work', '工作', 'me@omnimail.dev', 'imap', 'IMAP', 'password',
			'imap.example.com', 993, 'tls', 'smtp.example.com', 465, 'tls', 1000)`,
		`INSERT INTO contacts (id, name, email, company, title, is_vip, user_edited, updated_at)
		 VALUES ('cnt-lin', '林哲', 'linzhe@acme.io', 'Acme', 'Dev', 0, 1, 1000)`,
		`INSERT INTO contact_aliases (email, contact_id)
		 VALUES ('zhe.lin@gmail.com', 'cnt-lin')`,
		`INSERT INTO remote_mailboxes (
			id, account_id, remote_name, local_folder, uid_validity, last_uid, oldest_uid, history_exhausted, total_count, updated_at
		) VALUES
			('acc-1:INBOX', 'acc-1', 'INBOX', 'inbox', 1, 300, 151, 0, 300, 1000),
			('acc-1:Sent', 'acc-1', 'Sent', 'sent', 1, 50, 1, 1, 50, 1000)`,
		`INSERT INTO threads (id, account_id, subject, last_msg_at) VALUES
			('thr-1', 'acc-1', '方案对齐', 2000)`,
		`INSERT INTO messages (
			id, account_id, thread_id, remote_mailbox_id, remote_uid, rfc_message_id, folder,
			sender_name, sender_email, to_json, cc_json, subject, snippet, body_text, sent_at, received_at, is_unread
		) VALUES
			('m-1', 'acc-1', 'thr-1', 'acc-1:INBOX', 290, 'rfc-1', 'inbox',
			 '林哲', 'linzhe@acme.io', '[{"name":"我","email":"me@omnimail.dev"}]', '[]',
			 '方案对齐', '最近进展', '你好，确认下排期。', 2000, 2000, 0)`,
	}
	for _, s := range seed {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("seed failed: %v\nsql=%s", err, s)
		}
	}

	// INBOX 未耗尽（total=300, 本地仅 1 封）→ HistoryIncomplete=true, RemoteRemaining=299
	detail, err := GetConversationDetail(db, "contact:cnt-lin", nil, true)
	if err != nil {
		t.Fatalf("GetConversationDetail failed: %v", err)
	}
	if !detail.HistoryIncomplete || detail.RemoteRemaining != 299 {
		t.Fatalf("期望 HistoryIncomplete=true 且 RemoteRemaining=299，实际 incomplete=%v remaining=%d",
			detail.HistoryIncomplete, detail.RemoteRemaining)
	}
	if len(detail.HistoryAccountIDs) != 1 || detail.HistoryAccountIDs[0] != "acc-1" {
		t.Fatalf("期望 HistoryAccountIDs=['acc-1']，实际 %+v", detail.HistoryAccountIDs)
	}

	// 解析联系人主邮箱与别名邮箱
	peers, err := ResolveConversationPeerEmails(db, "contact:cnt-lin")
	if err != nil {
		t.Fatalf("ResolveConversationPeerEmails contact failed: %v", err)
	}
	if len(peers) != 2 || peers[0] != "linzhe@acme.io" || peers[1] != "zhe.lin@gmail.com" {
		t.Fatalf("联系人邮箱解析异常: %+v", peers)
	}

	// 通过 email:<alias> 同样能解析出合并后的主邮箱与别名
	viaAlias, err := ResolveConversationPeerEmails(db, "email:zhe.lin@gmail.com")
	if err != nil || len(viaAlias) != 2 {
		t.Fatalf("通过别名解析联系人邮箱异常: err=%v emails=%+v", err, viaAlias)
	}

	// 所有会话相关邮箱均已耗尽 → HistoryIncomplete=false
	if _, err := db.Exec(`UPDATE remote_mailboxes SET history_exhausted = 1, oldest_uid = 1 WHERE id = 'acc-1:INBOX'`); err != nil {
		t.Fatal(err)
	}
	detailDone, err := GetConversationDetail(db, "contact:cnt-lin", nil, true)
	if err != nil {
		t.Fatalf("GetConversationDetail after exhausted: %v", err)
	}
	if detailDone.HistoryIncomplete || detailDone.RemoteRemaining != 0 {
		t.Fatalf("耗尽后期望 HistoryIncomplete=false，实际 incomplete=%v remaining=%d",
			detailDone.HistoryIncomplete, detailDone.RemoteRemaining)
	}
}
