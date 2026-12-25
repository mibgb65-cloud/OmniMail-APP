package search

import (
	"testing"

	"omnimail/internal/mailrepair"
	"omnimail/internal/storage"
)

func TestSenderGroupsAcrossPages(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { storage.CheckpointAndClose(db) }()
	mailrepair.EnsureLegacyMailRepaired(db)
	_, err = db.Exec(`INSERT INTO accounts (id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','A','A','a@example.test','imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1);
 INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('t','a','组',1);
 INSERT INTO messages(id,account_id,thread_id,folder,subject,sender_name,sender_email,sent_at,received_at,is_unread) VALUES
 ('6','a','t','archive','组','小林','a@example.test',1,6,1),
 ('5','a','t','inbox','组','小林','A@example.test',1,5,0),
 ('4','a','t','inbox','组','小林','a@example.test',1,5,1),
 ('3','a','t','inbox','组','小林','b@example.test',1,3,1),
 ('2','a','t','inbox','组','小明','a@example.test',1,2,1),
 ('1','a','t','inbox','旧',' 小林 ','a@example.test',1,1,1),
 ('0','a','t','inbox','旧','','a@example.test',1,0,1);`)
	if err != nil {
		t.Fatal(err)
	}
	sender := SenderIdentity{Name: " 小林 ", Email: " A@example.test "}
	ctx := t.Context()
	if SetSenderGroup(ctx, db, SenderIdentity{Email: "bad"}, true) == nil {
		t.Fatal("无效地址")
	}
	for range 2 {
		if err := SetSenderGroup(ctx, db, sender, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := storage.CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := ListSenderGroups(ctx, db)
	if err != nil || len(rules) != 1 || rules[0].Email != "a@example.test" || rules[0].Name != "小林" {
		t.Fatal("保存或去重失败", err)
	}
	check := func(q MailSearchQuery, total int, ids string) MessageListPage {
		t.Helper()
		page, err := ListMessages(db, q, true)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, item := range page.Items {
			got += item.ID
		}
		if page.TotalCount != total || got != ids {
			t.Fatalf("总数 %d，邮件 %s，预期 %d，%s", page.TotalCount, got, total, ids)
		}
		return page
	}
	q := MailSearchQuery{Folder: "inbox", GroupBySender: true, Limit: 2}
	page := check(q, 6, "53")
	if g := page.Items[0].SenderGroup; g == nil || g.Count != 3 || g.Unread != 2 || page.NextCursor == "" {
		t.Fatal("聚合数量或游标错误", g)
	}
	q.Cursor = page.NextCursor
	check(q, 6, "20")
	q.Cursor = ""
	q.Limit = 50
	q.Tab = "unread"
	check(q, 5, "4320")
	q.Tab = "all"
	q.Keyword = "组"
	check(q, 5, "632")
	q.Keyword = ""
	q.ExactSender = &sender
	check(q, 3, "541")
	matches, err := MatchMailIDs(db, q, []string{"3", "2", "1"})
	if err != nil || len(matches) != 1 || matches[0] != "1" {
		t.Fatal("增量范围错误", err)
	}
	q.ExactSender = &SenderIdentity{Email: sender.Email}
	check(q, 1, "0")
	q.ExactSender = nil
	if err := SetSenderGroup(ctx, db, sender, false); err != nil {
		t.Fatal(err)
	}
	check(q, 6, "543210")
}
