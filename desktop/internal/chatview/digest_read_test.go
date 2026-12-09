package chatview

import (
	"slices"
	"strings"
	"testing"

	"omnimail/internal/mailsignal"
)

func TestCollectUnreadKeepsArchivedDuplicateAndExcludesGroup(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `INSERT INTO messages
		(id,account_id,thread_id,rfc_message_id,folder,sender_email,cc_json,is_unread,sent_at,received_at,raw_headers,snooze_until)
		VALUES ('live','a','thread','same','inbox','alice@example.test','[]',0,10,10,'',0),
		       ('copy','a','thread','same','archive','alice@example.test','[]',1,10,10,'',0),
		       ('group','a','other','group','inbox','alice@example.test','[{"email":"bob@example.test"}]',1,20,20,'',0),
		       ('cold','a','thread','cold','inbox','alice@example.test','[{"email":"bob@example.test"}]',1,30,30,'List-ID: updates.example.test',0),
		       ('unrelated','a','thread','unrelated','inbox','bob@example.test','[{"email":"alice@example.test"}]',1,35,35,'List-ID: updates.example.test',0),
		       ('trash','a','other','trash','trash','alice@example.test','[]',1,40,40,'',0),
		       ('snooze','a','other','snooze','inbox','alice@example.test','[]',1,45,45,'',9999999999999)`)
	ids, err := CollectUnreadMailIDs(db, "email:alice@example.test", nil)
	slices.Sort(ids)
	if err != nil || !slices.Equal(ids, []string{"cold", "copy"}) {
		t.Fatalf("应收集本会话的冷摘要邮件和归档未读副本：%v，%v", ids, err)
	}
	group, err := CollectUnreadMailIDs(db, "group:other", nil)
	if err != nil || !slices.Equal(group, []string{"group"}) {
		t.Fatalf("群聊未读范围错误：%v，%v", group, err)
	}
}

func TestDigestBackfillRejectsStaleContentAndIsIdempotent(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `INSERT INTO messages (id,account_id,thread_id,folder,sender_email,body_text,sent_at,received_at)
		VALUES ('mail','a','thread','inbox','alice@example.test','旧正文',1,1);
		INSERT INTO message_chat_digest(message_id,digest_ver) VALUES ('mail',0)`)
	snap, err := readDigestSnapshots(t.Context(), db, 1, nil)
	if err != nil || len(snap) != 1 {
		t.Fatalf("读取摘要快照：%d，%v", len(snap), err)
	}
	snap[0].digest = mailsignal.ComputeDigest(snap[0].sender, "", "", snap[0].text, "")
	execPagingSQL(t, db, `UPDATE messages SET body_text='新正文' WHERE id='mail'`)
	if n, err := writeDigestSnapshots(t.Context(), db, snap); err != nil || n != 0 {
		t.Fatalf("旧快照覆盖了新正文：%d，%v", n, err)
	}
	for _, want := range []int{1, 0} {
		if n, err := BackfillMissingDigestsBatch(db, 1); err != nil || n != want {
			t.Fatalf("回填数量 = %d，期望 %d，错误 %v", n, want, err)
		}
	}
	var preview string
	if err := db.QueryRow(`SELECT chat_preview FROM message_chat_digest WHERE message_id='mail'`).Scan(&preview); err != nil || preview != "新正文" {
		t.Fatalf("回填预览 = %q，错误 %v", preview, err)
	}
}

func TestMissingDigestListFallbackDoesNotWrite(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `INSERT INTO messages
		(id,account_id,thread_id,folder,sender_email,body_text,raw_headers,sent_at,received_at)
		VALUES ('old','a','thread','inbox','alice@example.test','旧正文','List-ID: updates.example.test',1,1),
		       ('new','a','thread','inbox','alice@example.test','最新正文','',2,2)`)
	got, err := ListConversations(db, ChatConversationQuery{Tab: "automated"})
	if err != nil || len(got.Items) != 1 || got.Items[0].LatestMailID != "new" || got.Items[0].Snippet != "最新正文" {
		t.Fatalf("缺摘要时没有保留自动邮件分类与最新预览：%+v，%v", got, err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM message_chat_digest`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("只读查询不应写入摘要：%d，%v", n, err)
	}
}

func TestChatCandidateCoveringPlan(t *testing.T) {
	db := newPagingTestDB(t)
	for _, folder := range []string{"", "starred", "trash", "snoozed"} {
		for _, scoped := range []bool{false, true} {
			var accounts, labels []string
			if scoped {
				accounts, labels = []string{"a"}, []string{"test-label"}
			}
			query, args := candidateSQL(accounts, folder, labels)
			plan := explainChatQuery(t, db, query, args...)
			if !strings.Contains(plan, "USING COVERING INDEX idx_msg_chat_recent") {
				t.Fatalf("范围 %q 未命中覆盖索引：%s", folder, plan)
			}
			for _, line := range strings.Split(plan, "\n") {
				if strings.Contains(line, "TEMP B-TREE") && line != "USE TEMP B-TREE FOR LAST TERM OF ORDER BY" {
					t.Fatalf("范围 %q 产生非并列项临时排序：%s", folder, plan)
				}
			}
		}
	}
}

func TestChatCandidateRowIDTieAcrossLimitMatchesLegacy(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `WITH RECURSIVE seq(n) AS (
		SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n < 1600
	) INSERT INTO messages(id,account_id,thread_id,folder,sender_email,received_at,sent_at,is_unread,is_starred)
	SELECT printf('m%04d',1601-n),'a','thread',CASE n%2 WHEN 0 THEN 'inbox' ELSE 'archive' END,
		'alice@example.test',100,99,n%2,n%3=0 FROM seq ORDER BY n`)
	rows, err := db.Query(`SELECT id FROM messages WHERE account_id='a'
		AND folder NOT IN ('drafts','trash','spam') AND snooze_until=0
		ORDER BY received_at DESC,sent_at DESC,rowid DESC LIMIT 1500`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var want []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		want = append(want, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	got, err := queryCandidateMessages(db, []string{"a"}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(want) != candidateLimit || len(got) != candidateLimit {
		t.Fatalf("候选数量：新 %d，旧 %d", len(got), len(want))
	}
	for i, msg := range got {
		if msg.id != want[i] {
			t.Fatalf("候选 #%d：新 %q，旧 %q", i+1, msg.id, want[i])
		}
	}
}
