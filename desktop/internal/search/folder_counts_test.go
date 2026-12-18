package search

import (
	"strings"
	"testing"
)

func TestFolderCountsReadSummaryOnly(t *testing.T) {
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
		if details := plan.String(); !strings.Contains(details, "mail_folder_counts") || strings.Contains(details, "TEMP B-TREE") {
			t.Fatalf("账户 %q 的计数查询未直接读取汇总：%s", account, details)
		}
	}
}

func TestSidebarKeepsOtherFoldersVisibleWhenFiltering(t *testing.T) {
	db := newLabelCountsDB(t)
	execLabelCountsSQL(t, db, `INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at,is_unread,is_starred) VALUES
		('a-1','acc-a','th-a','imap:a',100,100,1,0),
		('b-1','acc-b','th-b','imap:b',100,100,1,0),
		('b-2','acc-b','th-b','imap:b',101,101,1,1),
		('b-3','acc-b','th-b','imap:b',102,102,0,1),
		('b-4','acc-b','th-b','inbox',103,103,1,1)`)
	scoped, err := GetScopedCounts(db, "acc-a")
	if err != nil {
		t.Fatal(err)
	}
	if scoped.Counts["imap:a"] != 1 || scoped.Counts["imap:b"] != 0 || scoped.Counts["starred"] != 0 ||
		len(scoped.OtherFolderUnread) != 1 || scoped.OtherFolderUnread["imap:b"] != 2 {
		t.Fatalf("账户筛选和跨账户目录未读数混淆：%+v", scoped)
	}
	all, err := GetScopedCounts(db, "")
	if err != nil || all.Counts["imap:b"] != 2 || len(all.OtherFolderUnread) != 0 {
		t.Fatalf("全部账户的目录计数有误：%+v %v", all, err)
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

func TestDraftCountMatchesVisibleList(t *testing.T) {
	db := newLabelCountsDB(t)
	execLabelCountsSQL(t, db, `WITH RECURSIVE ids(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM ids WHERE i<9)
        INSERT INTO drafts(id,account_id,updated_at) SELECT 'draft-'||i,'acc-a',i FROM ids;
        INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at,is_unread)
        VALUES ('draftmsg-draft-1','acc-a','th-a','drafts',1000,1000,0);`)
	check := func(account string, want int) {
		t.Helper()
		q := MailSearchQuery{Folder: "drafts", Tab: "all", Limit: 1}
		if account != "" {
			q.AccountIDs = []string{account}
		}
		counts, err := GetScopedCounts(db, account)
		if err != nil {
			t.Fatal(err)
		}
		page, err := ListMessages(db, q, true)
		if err != nil {
			t.Fatal(err)
		}
		if counts.Counts["drafts"] != want || counts.Totals["drafts"] != want || page.TotalCount != want {
			t.Fatalf("草稿箱侧栏 %d，汇总 %d，列表 %d，期望 %d", counts.Counts["drafts"], counts.Totals["drafts"], page.TotalCount, want)
		}
	}
	check("", 2)
	check("acc-a", 2)
	check("acc-b", 0)
	execLabelCountsSQL(t, db, `UPDATE messages SET folder='trash' WHERE folder='drafts'`)
	check("", 0)
	execLabelCountsSQL(t, db, `UPDATE messages SET folder='drafts' WHERE id='draftmsg-draft-1'`)
	check("acc-a", 1)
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
