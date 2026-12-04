package chatview

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"

	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func newPagingTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = storage.CheckpointAndClose(db) })
	execPagingSQL(t, db, `INSERT INTO accounts
		(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('a','测试','A','me@example.test','imap','IMAP','password','imap.example.test',993,'tls','smtp.example.test',465,'tls',1);
		INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('thread','a','项目',1000),('other','a','其他',1000)`)
	return db
}

func execPagingSQL(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func TestGroupPagingPreservesFullConversationMetadata(t *testing.T) {
	db := newPagingTestDB(t)
	for i := range 62 {
		cc := `[{"email":"bob@example.test","name":"Bob"}]`
		if i >= 7 {
			cc = `[{"email":"bob@example.test","name":"Bob"},{"email":"carol@example.test","name":"Carol"}]`
		}
		if i >= 22 {
			cc = `[{"email":"bob@example.test","name":"Bob"},{"email":"carol@example.test","name":"Carol"},{"email":"dan@example.test","name":"Dan"}]`
		}
		subject := "项目"
		if i == 0 {
			subject = "最早主题"
		}
		id := fmt.Sprintf("mail-%03d", i)
		execPagingSQL(t, db, `INSERT INTO messages
			(id,account_id,thread_id,folder,sender_email,cc_json,subject,body_text,body_html_sanitized,sent_at,received_at,has_attachments)
			VALUES (?,'a','thread','inbox','alice@example.test',?,?,'回复正文','<table><tr><td>回复正文</td></tr></table>',1000,1000,?)`,
			id, cc, subject, i == 0)
	}
	execPagingSQL(t, db, `INSERT INTO attachments(id,message_id,filename,ext,mime_type,size_bytes,kind,is_inline,status)
		VALUES ('att','mail-000','older.pdf','pdf','application/pdf',64,'pdf',0,'ready')`)
	if n, err := BackfillMissingDigestsBatch(db, 200); err != nil || n != 62 {
		t.Fatalf("回填 %d：%v", n, err)
	}
	d, err := GetConversationDetail(db, "group:thread", []string{"a"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if d.TotalMessageCount != 62 || d.Conversation.TotalCount != 62 || len(d.Messages) != 50 || !d.HasMoreOlder ||
		len(d.Participants) != 4 || len(d.Topics) != 2 || len(d.SharedAttachments) != 1 || d.SharedAttachments[0].Name != "older.pdf" {
		t.Fatalf("首屏未保留全会话元数据：总数 %d、气泡 %d、成员 %d、主题 %d、附件 %d", d.TotalMessageCount,
			len(d.Messages), len(d.Participants), len(d.Topics), len(d.SharedAttachments))
	}
	if len(d.AllMessageIDs) != 62 {
		t.Fatalf("全会话 ID 数 = %d，期望 62", len(d.AllMessageIDs))
	}
	for i, id := range d.AllMessageIDs {
		if id != fmt.Sprintf("mail-%03d", i) {
			t.Fatalf("全会话 ID 的时间并列排序错误：第 %d 项 = %q", i, id)
		}
	}
	for i, b := range d.Messages {
		if b.ID != fmt.Sprintf("mail-%03d", i+12) || !b.HasBodyHTML || !b.PreferRichHTML ||
			(b.BodyHTML != "") != (i >= 45) || b.FullParagraphs != nil {
			t.Fatalf("首屏第 %d 条的顺序、HTML 或段落标记异常", i)
		}
		want := []string(nil)
		if i == 10 {
			want = []string{"Dan"}
		}
		if !slices.Equal(b.CcAddedNames, want) {
			t.Fatalf("首屏 %s 新增群成员为 %v，期望 %v", b.ID, b.CcAddedNames, want)
		}
	}
	q := ChatConversationPageQuery{PeerKey: "group:thread", AccountIDs: []string{"a"}, BeforeCursor: d.NextBeforeCursor, Limit: 6}
	for _, start := range []int{6, 0} {
		page, err := GetConversationPage(db, q, true)
		if err != nil || len(page.Messages) != 6 || page.TotalMessageCount != 62 || page.HasMoreOlder != (start > 0) {
			t.Fatalf("历史页起点 %d：%+v，%v", start, page, err)
		}
		for i, b := range page.Messages {
			want := []string(nil)
			if start+i == 7 {
				want = []string{"Carol"}
			}
			if b.ID != fmt.Sprintf("mail-%03d", start+i) || b.BodyHTML != "" || !b.HasBodyHTML || !slices.Equal(b.CcAddedNames, want) {
				t.Fatalf("历史页 %s 游标、HTML 或 CC 不符：%v", b.ID, b.CcAddedNames)
			}
		}
		q.BeforeCursor = page.NextBeforeCursor
	}
	q.BeforeCursor = "invalid!"
	if _, err := GetConversationPage(db, q, true); err == nil {
		t.Fatal("无效游标应被拒绝")
	}
	execPagingSQL(t, db, `DELETE FROM messages WHERE id='mail-002'`)
	refreshed, err := GetConversationDetail(db, "group:thread", []string{"a"}, true)
	if err != nil || len(refreshed.AllMessageIDs) != 61 || slices.Contains(refreshed.AllMessageIDs, "mail-002") {
		t.Fatalf("全量 ID 未反映历史消息删除：总数 %d，错误 %v", len(refreshed.AllMessageIDs), err)
	}
}

func TestOnDemandBubbleHTMLRespectsDangerAndRemoteSettings(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `INSERT INTO messages
		(id,account_id,thread_id,folder,body_html_sanitized,security_json,has_remote_images,remote_images_allowed,sent_at,received_at)
		VALUES ('mail','a','thread','inbox','<img data-omnimail-src="https://img.example.test/p.png">','{"level":"danger"}',1,1,1,1)`)
	for _, block := range []bool{true, false} {
		got, err := GetBubbleHTML(db, " mail ", block)
		if err != nil || got.MailID != "mail" || !got.HasRemoteImages || got.RemoteImagesAllowed ||
			!strings.Contains(got.BodyHTML, `data-omnimail-src=`) {
			t.Fatalf("危险邮件错误放行或未返回：%+v，%v", got, err)
		}
	}
	execPagingSQL(t, db, `UPDATE messages SET security_json='' WHERE id='mail'`)
	got, err := GetBubbleHTML(db, "mail", true)
	wantSrc := `<img src="` + security.BuildProxiedRemoteImageURL("mail", "https://img.example.test/p.png") + `"`
	if err != nil || !got.RemoteImagesAllowed || !strings.Contains(got.BodyHTML, wantSrc) {
		t.Fatalf("单封邮件放行未正确还原：%+v，%v", got, err)
	}
	if _, err := GetBubbleHTML(db, " ", true); err == nil {
		t.Fatal("空邮件 ID 应被拒绝")
	}
}
