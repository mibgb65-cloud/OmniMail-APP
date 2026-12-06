package chatview

import (
	"slices"
	"strings"
	"testing"
)

func TestChatPageBeyondCandidateLimit(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `WITH RECURSIVE seq(n) AS (
		SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n < 1501
	) INSERT INTO messages(id,account_id,thread_id,folder,rfc_message_id,sender_email,cc_json,subject,sent_at,received_at,is_unread)
	SELECT printf('m%04d',n),'a','thread','inbox',printf('r%04d',n),'alice@example.test',
		'[{"email":"bob@example.test"}]',CASE WHEN n=1 THEN '最早主题' ELSE '项目' END,
		CASE WHEN n=1 THEN 0 ELSE n END,n,0 FROM seq;
	INSERT INTO messages(id,account_id,thread_id,folder,rfc_message_id,sender_email,cc_json,sent_at,received_at,is_unread)
	VALUES ('late-copy','a','thread','archive','r0001','alice@example.test','[{"email":"bob@example.test"}]',1600,1600,1)`)
	d, err := GetConversationDetail(db, "group:thread", []string{"a"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if d.TotalMessageCount != 1501 || len(d.Messages) != 50 || !d.HasMoreOlder || d.Conversation.UnreadCount != 1 ||
		len(d.Topics) != 2 || d.AllMessageIDs[0] != "m0001" || slices.Contains(d.AllMessageIDs, "late-copy") {
		t.Fatalf("会话未保留上限之外的元数据或未折叠归档副本：%d/%d，主题 %d", d.TotalMessageCount, len(d.Messages), len(d.Topics))
	}
	page, err := GetConversationPage(db, ChatConversationPageQuery{
		PeerKey: "group:thread", BeforeCursor: encodeBubbleCursor(rawChatMsg{id: "m0004", sentAt: 4, receivedAt: 4}),
	}, true)
	if err != nil || len(page.Messages) != 3 || page.HasMoreOlder ||
		page.Messages[0].ID != "m0001" || page.Messages[2].ID != "m0003" || !page.Messages[0].Unread {
		t.Fatalf("最早页应按完整三元键严格早于锚点：%+v，%v", page, err)
	}
}

func TestChatInlineAndLazyHTMLHaveSameColorRewrite(t *testing.T) {
	db := newPagingTestDB(t)
	const body = `<style>@media (prefers-color-scheme: dark){p{color:white}}</style><table><tr><td>正文</td></tr></table>`
	execPagingSQL(t, db, `INSERT INTO messages
		(id,account_id,thread_id,folder,sender_email,body_text,body_html_sanitized,sent_at,received_at)
		VALUES ('mail','a','thread','inbox','news@example.test','正文',?,1,1)`, body)
	d, err := GetConversationDetail(db, "email:news@example.test", nil, true)
	if err != nil || len(d.Messages) != 1 {
		t.Fatalf("读取详情失败：%d，%v", len(d.Messages), err)
	}
	lazy, err := GetBubbleHTML(db, "mail", true)
	if err != nil || d.Messages[0].BodyHTML != "" || !d.Messages[0].HasBodyHTML ||
		lazy.BodyHTML != renderChatBubbleHTML("mail", body, d.Messages[0].RemoteImagesAllowed) ||
		!strings.Contains(lazy.BodyHTML, `data-theme="dark"`) || strings.Contains(lazy.BodyHTML, "prefers-color-scheme") {
		t.Fatalf("纯文本首屏按需 HTML 色彩改写异常：%v", err)
	}
}

func TestAutomatedChatPageDefaultsAndClamp(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `WITH RECURSIVE seq(n) AS (
		SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n < 125
	) INSERT INTO messages(id,account_id,thread_id,folder,sender_email,sent_at,received_at)
	SELECT printf('auto-%03d',n),'a','thread','inbox','noreply@example.test',n,n FROM seq`)
	const peer = "email:noreply@example.test"
	d, err := GetConversationDetail(db, peer, nil, true)
	if err != nil || d.Conversation.Kind != "automated" || len(d.Messages) != 20 || !d.HasMoreOlder {
		t.Fatalf("通知会话首屏：分类 %q，气泡 %d，错误 %v", d.Conversation.Kind, len(d.Messages), err)
	}
	for _, tc := range []struct{ limit, want int }{{0, 30}, {-5, 1}, {1 << 30, 100}} {
		p, err := GetConversationPage(db, ChatConversationPageQuery{
			PeerKey: peer, BeforeCursor: d.NextBeforeCursor, Limit: tc.limit,
		}, true)
		if err != nil || len(p.Messages) != tc.want || p.TotalMessageCount != 125 || !p.HasMoreOlder ||
			p.Messages[len(p.Messages)-1].ID != "auto-105" {
			t.Fatalf("分页 limit=%d：气泡 %d，总数 %d，错误 %v", tc.limit, len(p.Messages), p.TotalMessageCount, err)
		}
	}
}
