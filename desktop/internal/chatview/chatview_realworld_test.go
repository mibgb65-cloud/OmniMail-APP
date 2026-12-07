package chatview

import (
	"strings"
	"testing"

	"omnimail/internal/storage"
)

func TestRealWorldNewsletterClassificationHtmlAndPendingGuard(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer storage.CheckpointAndClose(db)

	stmts := []string{
		`INSERT INTO accounts (
			id, name, short_tag, email, provider, provider_label, auth_mode,
			imap_host, imap_port, imap_security, smtp_host, smtp_port, smtp_security, created_at
		) VALUES ('acc-1', 'Personal', 'Gmail', 'me@gmail.com', 'gmail', 'Gmail', 'oauth',
			'imap.gmail.com', 993, 'tls', 'smtp.gmail.com', 465, 'tls', 1000)`,
		`INSERT INTO contacts (id, name, email, is_vip, user_edited, updated_at) VALUES
			('cnt-nyt', 'The New York Times', 'editorpicks@nytimes.com', 0, 0, 1000),
			('cnt-sp', 'Spaceship', 'hello@spaceship.com', 0, 0, 1000),
			('cnt-voxi', 'Voxi UK', 'promo@e.voxi.co.uk', 0, 0, 1000),
			('cnt-human', 'Colleague', 'colleague@company.io', 0, 0, 1000)`,
		`INSERT INTO threads (id, account_id, subject, last_msg_at) VALUES
			('t-nyt', 'acc-1', 'Bigfoot paper trail', 2000),
			('t-sp', 'acc-1', 'Monthly platform updates', 3000),
			('t-vx', 'acc-1', 'Last chance', 4000),
			('t-hm', 'acc-1', 'Release check', 5000)`,
		`INSERT INTO messages (
			id, account_id, thread_id, rfc_message_id, folder, sender_name, sender_email,
			to_json, cc_json, subject, snippet, body_text, body_html_sanitized, has_remote_images, sent_at, received_at, is_unread
		) VALUES
		('m-nyt', 'acc-1', 't-nyt', 'r-nyt', 'inbox', 'The New York Times', 'editorpicks@nytimes.com',
		 '[{"email":"me@gmail.com"}]', '[]', 'Bigfoot paper trail', 'The U.S. Forest Service...',
		 'This photo is an A.I. fake. Can you tell? -> Book Review' || char(10) || 'To stop receiving From The Times, unsubscribe.',
		 '<table><tr><td><img data-omnimail-blocked-src="https://nyt.com/hero.jpg"></td></tr></table>', 1, 2000, 2000, 1),
		('m-sp', 'acc-1', 't-sp', 'r-sp', 'inbox', 'Spaceship', 'hello@spaceship.com',
		 '[{"email":"me@gmail.com"}]', '[]', 'Monthly updates', 'Discover Spaceship',
		 'Read more <https://www.spaceship.com/blog/?tab=release-notes>' || char(10) || 'Manage preferences or unsubscribe.',
		 '<div><img src="https://spaceship.com/banner.png"><a href="https://www.spaceship.com/blog/?tab=release-notes">Read more</a></div>', 1, 3000, 3000, 0),
		('m-vx', 'acc-1', 't-vx', 'r-vx', 'inbox', 'Voxi UK', 'promo@e.voxi.co.uk',
		 '[{"email":"me@gmail.com"}]', '[]', 'Last chance', '<!doctype html><html><body>50GB</body></html>',
		 '<!doctype html><html><body>50GB for £10</body></html>',
		 '<html><body><div>50GB for £10</div></body></html>', 0, 4000, 4000, 0),
		('m-hm', 'acc-1', 't-hm', 'r-hm', 'inbox', 'Colleague', 'colleague@company.io',
		 '[{"email":"me@gmail.com"}]', '[]', 'Release check', 'Check link',
		 'Here is the build log <https://ci.company.io/job?id=42>' || char(10) || 'Need help? Contact us.',
		 '<div>Here is the build log</div>', 0, 5000, 5000, 1)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("seed failed: %v", err)
		}
	}

	directList, err := ListConversations(db, ChatConversationQuery{Tab: "direct"})
	if err != nil {
		t.Fatalf("ListConversations direct: %v", err)
	}
	if directList.DirectCount != 1 || directList.AutomatedCount != 3 {
		t.Fatalf("expected 1 direct & 3 automated, got direct=%d automated=%d", directList.DirectCount, directList.AutomatedCount)
	}

	autoList, _ := ListConversations(db, ChatConversationQuery{Tab: "automated"})
	for _, it := range autoList.Items {
		if strings.Contains(strings.ToLower(it.Snippet), "<!doctype") {
			t.Fatalf("snippet leaked raw doctype html: %q", it.Snippet)
		}
	}

	nytDetail, err := GetConversationDetail(db, "contact:cnt-nyt", nil, true)
	if err != nil || nytDetail.Conversation.Kind != "automated" || nytDetail.PendingReply != nil {
		t.Fatalf("expected NYT automated with nil PendingReply, got kind=%s pending=%+v", nytDetail.Conversation.Kind, nytDetail.PendingReply)
	}
	if nytDetail.Messages[0].PreferRichHTML || !nytDetail.Messages[0].HasBodyHTML {
		t.Fatalf("expected NYT bubble pure-text default (PreferRichHTML=false, HasBodyHTML=true), got %+v", nytDetail.Messages[0])
	}

	hmDetail, _ := GetConversationDetail(db, "contact:cnt-human", nil, true)
	if hmDetail.PendingReply != nil {
		t.Fatalf("URL query ?id=42 and 'Need help?' must not trigger false PendingReply: %+v", hmDetail.PendingReply)
	}

	if err := SetPeerCategoryOverride(db, "contact:cnt-sp", "direct"); err != nil {
		t.Fatalf("SetPeerCategoryOverride: %v", err)
	}
	spDetail, _ := GetConversationDetail(db, "contact:cnt-sp", nil, true)
	if spDetail.Conversation.Kind != "direct" || spDetail.Conversation.ManualCategory != "direct" {
		t.Fatalf("expected manual override to direct, got %+v", spDetail.Conversation)
	}
}
