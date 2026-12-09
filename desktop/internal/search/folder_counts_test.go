package search

import (
	"strings"
	"testing"
)

func TestFolderCountsCoveringIndex(t *testing.T) {
	db := newLabelCountsDB(t)
	for _, account := range []string{"", "acc-a"} {
		filter, args := "", []any(nil)
		if account != "" {
			filter, args = " WHERE account_id = ?", []any{account}
		}
		rows, err := db.Query("EXPLAIN QUERY PLAN "+folderCountsSQL(filter), args...)
		if err != nil {
			t.Fatal(err)
		}
		var plan strings.Builder
		for rows.Next() {
			var id, parent, unused int
			var detail string
			if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			plan.WriteString(detail + "\n")
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if details := plan.String(); !strings.Contains(details, "USING COVERING INDEX idx_msg_counts_cover") || strings.Contains(details, "TEMP B-TREE") {
			t.Fatalf("账户 %q 的计数查询未使用顺序覆盖扫描：%s", account, details)
		}
	}
}

func TestFolderCountsAccumulateAcrossAccounts(t *testing.T) {
	db := newLabelCountsDB(t)
	execLabelCountsSQL(t, db, `UPDATE messages SET is_starred = 1;
		INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at,is_unread,is_starred)
		VALUES ('msg-b2','acc-b','th-b','inbox',1,1,0,1),
		       ('msg-b3','acc-b','th-b','spam',1,1,0,1);`)
	for _, tc := range []struct {
		account      string
		total, stars int
	}{{"", 2, 3}, {"acc-a", 1, 2}} {
		got, err := GetFolderCounts(db, tc.account)
		if err != nil || got.Totals["inbox"] != tc.total || got.Counts["inbox"] != 1 ||
			got.Counts["starred"] != tc.stars || got.Totals["starred"] != tc.stars {
			t.Fatalf("账户 %q 的计数错误：%+v，%v", tc.account, got, err)
		}
	}
}

func TestFolderCountsDraftsMatchListAfterMoveToTrashAndRestore(t *testing.T) {
	db := newLabelCountsDB(t)
	// 用真实本地草稿镜像行替换种子里的远端草稿，复现 Issue #118：唯一草稿移入回收站而 drafts 表仍保留记录
	execLabelCountsSQL(t, db, `
		DELETE FROM messages WHERE id = 'msg-a2';
		INSERT INTO messages (id,account_id,thread_id,folder,sent_at,received_at,is_unread)
		VALUES ('draftmsg-local-draft','acc-a','th-a','drafts',3000,3000,0);`)

	assertDraftScope := func(accountID string, wantDrafts, wantTrashTotal int) {
		t.Helper()
		counts, err := GetScopedCounts(db, accountID)
		if err != nil {
			t.Fatal(err)
		}
		q := MailSearchQuery{Folder: "drafts", Tab: "all"}
		if accountID != "" {
			q.AccountIDs = []string{accountID}
		}
		page, err := ListMessages(db, q, true)
		if err != nil {
			t.Fatal(err)
		}
		if page.TotalCount != wantDrafts || len(page.Items) != wantDrafts {
			t.Fatalf("账户 %q 草稿列表数量 = %d/%d，期望 %d", accountID, page.TotalCount, len(page.Items), wantDrafts)
		}
		if counts.Counts["drafts"] != wantDrafts || counts.Totals["drafts"] != wantDrafts {
			t.Fatalf("账户 %q 侧栏草稿计数 = %d（总数 %d），期望与列表一致为 %d", accountID, counts.Counts["drafts"], counts.Totals["drafts"], wantDrafts)
		}
		if counts.Totals["trash"] != wantTrashTotal {
			t.Fatalf("账户 %q 回收站总数 = %d，期望 %d", accountID, counts.Totals["trash"], wantTrashTotal)
		}
	}

	assertDraftScope("", 1, 1)
	assertDraftScope("acc-a", 1, 0)
	assertDraftScope("acc-b", 0, 1)

	// 移至回收站（drafts 表仍保留 local-draft 记录）
	execLabelCountsSQL(t, db, `UPDATE messages SET folder = 'trash' WHERE id = 'draftmsg-local-draft'`)
	assertDraftScope("", 0, 2)
	assertDraftScope("acc-a", 0, 1)
	assertDraftScope("acc-b", 0, 1)

	// 从回收站恢复回草稿箱
	execLabelCountsSQL(t, db, `UPDATE messages SET folder = 'drafts' WHERE id = 'draftmsg-local-draft'`)
	assertDraftScope("", 1, 1)
	assertDraftScope("acc-a", 1, 0)
}
