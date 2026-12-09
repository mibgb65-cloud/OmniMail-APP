package chatview

import (
	"testing"

	"omnimail/internal/storage"
)

func TestChatConversationsAliasGroupAndAutomated(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer storage.CheckpointAndClose(db)

	seedSQL := []string{
		`INSERT INTO accounts (
			id, name, short_tag, email, provider, provider_label, auth_mode,
			imap_host, imap_port, imap_security, smtp_host, smtp_port, smtp_security, created_at
		) VALUES ('acc-1', 'Work', '工作', 'me@omnimail.dev', 'imap', 'IMAP', 'password',
			'imap.example.com', 993, 'tls', 'smtp.example.com', 465, 'tls', 1000)`,
		`INSERT INTO contacts (id, name, email, company, title, is_vip, user_edited, updated_at)
		 VALUES ('cnt-lin', '林哲', 'linzhe@acme.io', 'Acme Cloud', '架构师', 1, 1, 1000)`,
		`INSERT INTO contact_aliases (email, contact_id)
		 VALUES ('zhe.lin@gmail.com', 'cnt-lin')`,
		`INSERT INTO threads (id, account_id, subject, last_msg_at) VALUES
			('thr-1', 'acc-1', 'Q2 网关设计方案', 2000),
			('thr-2', 'acc-1', '补充个人邮箱说明', 3000),
			('thr-grp', 'acc-1', '多端联调排期', 4000),
			('thr-bot', 'acc-1', '[GitHub] Build passed', 5000)`,
		`INSERT INTO messages (
			id, account_id, thread_id, rfc_message_id, folder, sender_name, sender_email,
			to_json, cc_json, subject, snippet, body_text, sent_at, received_at, is_unread
		) VALUES
		('m-1', 'acc-1', 'thr-1', 'rfc-1', 'sent', '我', 'me@omnimail.dev',
		 '[{"name":"林哲","email":"linzhe@acme.io"}]', '[]', 'Q2 网关设计方案', '初稿请查收',
		 '林哲你好，初稿已上传。', 2000, 2000, 0),
		('m-2', 'acc-1', 'thr-2', 'rfc-2', 'inbox', 'Zhe Personal', 'zhe.lin@gmail.com',
		 '[{"name":"我","email":"me@omnimail.dev"}]', '[]', 'Re: Q2 网关设计方案', '两个问题确认',
		 '我看了方案，周五 18:00 前确认两点：' || char(10) || '1. 灰度比例定在 10% 还是 20%？' || char(10) || '2. 压测报告需要附带峰值曲线吗？' || char(10) || char(10) || 'On Tue, me@omnimail.dev wrote:' || char(10) || '> 初稿已上传',
		 3000, 3000, 1),
		('m-g1', 'acc-1', 'thr-grp', 'rfc-g1', 'inbox', '林哲', 'linzhe@acme.io',
		 '[{"name":"我","email":"me@omnimail.dev"}]', '[{"name":"陈瑶","email":"chenyao@acme.io"}]',
		 '多端联调排期', '周三联调', '各位，周三下午我们先对齐接口。', 3500, 3500, 1),
		('m-g2', 'acc-1', 'thr-grp', 'rfc-g2', 'inbox', '陈瑶', 'chenyao@acme.io',
		 '[{"name":"我","email":"me@omnimail.dev"},{"name":"林哲","email":"linzhe@acme.io"}]',
		 '[{"name":"周航","email":"zhouhang@acme.io"}]',
		 'Re: 多端联调排期', '拉上周航一起看', '收到，我把客户端负责人周航也拉进来。', 4000, 4000, 1),
		('m-bot', 'acc-1', 'thr-bot', 'rfc-bot', 'inbox', 'GitHub Actions', 'noreply@github.com',
		 '[{"name":"我","email":"me@omnimail.dev"}]', '[]', '[GitHub] Build passed', 'CI green',
		 'Workflow build succeeded.', 5000, 5000, 1)`,
	}
	for _, s := range seedSQL {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("seed failed: %v\nsql=%s", err, s)
		}
	}

	directList, err := ListConversations(db, ChatConversationQuery{Tab: "direct"})
	if err != nil {
		t.Fatalf("ListConversations direct: %v", err)
	}
	if directList.DirectCount != 1 || directList.GroupCount != 1 || directList.AutomatedCount != 1 {
		t.Fatalf("unexpected counts: %+v", directList)
	}
	if len(directList.Items) != 1 || directList.Items[0].PeerKey != "contact:cnt-lin" {
		t.Fatalf("expected merged contact:cnt-lin, got %+v", directList.Items)
	}
	if directList.Items[0].TotalCount != 2 || directList.Items[0].UnreadCount != 1 {
		t.Fatalf("expected 2 merged messages & 1 unread, got %+v", directList.Items[0])
	}
	if len(directList.VipPins) != 1 || directList.VipPins[0].UnreadCount != 1 {
		t.Fatalf("unexpected vip pins: %+v", directList.VipPins)
	}

	detail, err := GetConversationDetail(db, "contact:cnt-lin", nil, true)
	if err != nil {
		t.Fatalf("GetConversationDetail direct: %v", err)
	}
	if len(detail.Messages) != 2 {
		t.Fatalf("expected 2 bubbles in merged direct chat, got %d", len(detail.Messages))
	}
	lastBubble := detail.Messages[1]
	if lastBubble.ViaAliasEmail != "zhe.lin@gmail.com" || !lastBubble.HasTrimmedQuote {
		t.Fatalf("expected alias badge & quote trim, got %+v", lastBubble)
	}
	if detail.PendingReply == nil || len(detail.PendingReply.Questions) != 2 || detail.PendingReply.DeadlineText == "" {
		t.Fatalf("expected pending reply card with 2 questions & deadline, got %+v", detail.PendingReply)
	}
	if detail.GroupSuggestion == nil || len(detail.GroupSuggestion.Members) == 0 {
		t.Fatalf("expected co-occurrence group suggestion, got %+v", detail.GroupSuggestion)
	}

	grpDetail, err := GetConversationDetail(db, "group:thr-grp", nil, true)
	if err != nil {
		t.Fatalf("GetConversationDetail group: %v", err)
	}
	if len(grpDetail.Messages) != 2 || len(grpDetail.Messages[1].CcAddedNames) != 1 || grpDetail.Messages[1].CcAddedNames[0] != "周航" {
		t.Fatalf("expected CcAddedNames=[周航] on 2nd group bubble, got %+v", grpDetail.Messages)
	}

	unreadIDs, err := CollectUnreadMailIDs(db, "contact:cnt-lin", nil)
	if err != nil || len(unreadIDs) != 1 || unreadIDs[0] != "m-2" {
		t.Fatalf("expected unread m-2, got %v (err=%v)", unreadIDs, err)
	}

	allList, err := ListConversations(db, ChatConversationQuery{})
	if err != nil || len(allList.Items) != 3 {
		t.Fatalf("expected default unified list to include all 3 conversations, got %+v (err=%v)", allList.Items, err)
	}
	peopleList, err := ListConversations(db, ChatConversationQuery{Tab: "people"})
	if err != nil || len(peopleList.Items) != 2 {
		t.Fatalf("expected people filter to include direct+group (2), got %+v (err=%v)", peopleList.Items, err)
	}

	if _, err := db.Exec(`INSERT INTO attachments (id, message_id, filename, ext, mime_type, size_bytes, kind, is_inline, status) VALUES
		('att-shot', 'm-2', '', 'png', 'image/png', 24576, 'image', 1, 'ready'),
		('att-tiny-sig', 'm-2', 'logo.png', 'png', 'image/png', 2048, 'image', 1, 'ready')`); err != nil {
		t.Fatalf("insert inline attachments: %v", err)
	}
	detailWithShot, err := GetConversationDetail(db, "contact:cnt-lin", nil, true)
	if err != nil {
		t.Fatalf("GetConversationDetail with inline screenshot: %v", err)
	}
	gotAtts := detailWithShot.Messages[1].Attachments
	if len(gotAtts) != 1 || gotAtts[0].ID != "att-shot" || gotAtts[0].Name != "正文截图.png" {
		t.Fatalf("expected >=8KB inline screenshot extracted & <8KB logo skipped, got %+v", gotAtts)
	}
}
