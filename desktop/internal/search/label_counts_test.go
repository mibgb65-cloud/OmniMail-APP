package search

import (
	"database/sql"
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"omnimail/internal/storage"
)

const sidebarTestLabel = "lbl-sidebar-test"

func newLabelCountsDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = storage.CheckpointAndClose(db) })

	execLabelCountsSQL(t, db, `
		INSERT INTO accounts (id,name,short_tag,email,provider,provider_label,auth_mode,
			imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES
			('acc-a','A','A','a@example.test','imap','IMAP','password','imap.example.test',993,'SSL/TLS','smtp.example.test',465,'SSL/TLS',1),
			('acc-b','B','B','b@example.test','imap','IMAP','password','imap.example.test',993,'SSL/TLS','smtp.example.test',465,'SSL/TLS',1);
		INSERT INTO threads (id,account_id,subject,last_msg_at) VALUES
			('th-a','acc-a','测试',3000), ('th-b','acc-b','测试',1000);
		INSERT INTO messages (id,account_id,thread_id,folder,sent_at,received_at) VALUES
			('msg-a1','acc-a','th-a','inbox',3000,3000),
			('msg-a2','acc-a','th-a','drafts',2000,2000),
			('msg-b1','acc-b','th-b','trash',1000,1000);
		INSERT INTO drafts (id,account_id,updated_at) VALUES ('local-draft','acc-a',3000);
		INSERT INTO labels (id,name,color) VALUES ('lbl-sidebar-test','侧栏测试','#2563eb');`)
	return db
}

func execLabelCountsSQL(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func applySidebarTestLabel(t *testing.T, db *sql.DB, ids ...string) {
	t.Helper()
	if err := ApplyLabels(db, ids, []string{sidebarTestLabel}, nil); err != nil {
		t.Fatal(err)
	}
}

func assertSidebarLabelCount(t *testing.T, db *sql.DB, accountID string, want int) FolderCounts {
	t.Helper()
	counts, err := GetScopedCounts(db, accountID)
	if err != nil {
		t.Fatal(err)
	}
	expected := make(map[string]int)
	if want > 0 {
		expected[sidebarTestLabel] = want
	}
	if counts.Labels == nil || !maps.Equal(counts.Labels, expected) {
		t.Fatalf("账户 %q：标签计数 = %v，期望非 nil 的 %v", accountID, counts.Labels, expected)
	}
	return counts
}

func TestLabelCountsMatchAllPages(t *testing.T) {
	db := newLabelCountsDB(t)
	applySidebarTestLabel(t, db, "msg-a1", "msg-a2")
	q := MailSearchQuery{Folder: "all", Tab: "all", LabelIDs: []string{sidebarTestLabel}, Limit: 1}
	for i, wantID := range []string{"msg-a1", "msg-a2"} {
		page, err := ListMessages(db, q, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || page.Items[0].ID != wantID {
			t.Fatalf("第 %d 页未返回预期邮件 %q", i+1, wantID)
		}
		counts := assertSidebarLabelCount(t, db, "", 2)
		if page.TotalCount != counts.Labels[sidebarTestLabel] {
			t.Fatalf("第 %d 页列表总数 = %d，标签总数 = %d", i+1, page.TotalCount, counts.Labels[sidebarTestLabel])
		}
		if (i == 0) != (page.NextCursor != "") {
			t.Fatalf("第 %d 页的下一页游标状态不正确", i+1)
		}
		q.Cursor = page.NextCursor
	}
}

func TestLabelCountsAccountScope(t *testing.T) {
	db := newLabelCountsDB(t)
	applySidebarTestLabel(t, db, "msg-a1", "msg-a2", "msg-b1")
	for _, tc := range []struct {
		accountID string
		want      int
	}{{"", 3}, {"acc-a", 2}, {"acc-b", 1}, {"acc-missing", 0}} {
		counts := assertSidebarLabelCount(t, db, tc.accountID, tc.want)
		q := MailSearchQuery{Folder: "all", Tab: "all", LabelIDs: []string{sidebarTestLabel}, Limit: 1}
		if tc.accountID != "" {
			q.AccountIDs = []string{tc.accountID}
		}
		page, err := ListMessages(db, q, true)
		if err != nil {
			t.Fatal(err)
		}
		if page.TotalCount != counts.Labels[sidebarTestLabel] {
			t.Fatalf("账户 %q：列表总数 = %d，标签总数 = %d", tc.accountID, page.TotalCount, counts.Labels[sidebarTestLabel])
		}
	}
}

func TestLabelCountsFollowLabelChangesAndMessageDeletion(t *testing.T) {
	db := newLabelCountsDB(t)
	assertSidebarLabelCount(t, db, "", 0)
	applySidebarTestLabel(t, db, "msg-a1", "msg-a2")
	assertSidebarLabelCount(t, db, "", 2)
	if err := ApplyLabels(db, []string{"msg-a1"}, nil, []string{sidebarTestLabel}); err != nil {
		t.Fatal(err)
	}
	assertSidebarLabelCount(t, db, "", 1)
	execLabelCountsSQL(t, db, `DELETE FROM messages WHERE id = 'msg-a2'`)
	counts := assertSidebarLabelCount(t, db, "", 0)
	var remaining int
	if err := db.QueryRow(`SELECT COUNT(*) FROM message_labels WHERE label_id = ?`, sidebarTestLabel).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("邮件标签关联应被级联删除，剩余 = %d，错误：%v", remaining, err)
	}
	encoded, err := json.Marshal(counts)
	if err != nil || !strings.Contains(string(encoded), `"labels":{}`) {
		t.Fatalf("无标签时应序列化为空对象：%s，错误：%v", encoded, err)
	}
}

func TestLabelCountsAreOptional(t *testing.T) {
	db := newLabelCountsDB(t)
	applySidebarTestLabel(t, db, "msg-a1")
	execLabelCountsSQL(t, db, `UPDATE messages SET is_starred = 1 WHERE id = 'msg-a1'`)
	want := assertSidebarLabelCount(t, db, " acc-a ", 1)
	checkFolderCounts := func(got FolderCounts, err error) {
		t.Helper()
		if err != nil || !maps.Equal(got.Counts, want.Counts) || !maps.Equal(got.Totals, want.Totals) {
			t.Fatalf("文件夹计数不得依赖标签数据：%+v，错误：%v", got, err)
		}
		if got.Labels == nil || len(got.Labels) != 0 {
			t.Fatalf("只查文件夹或标签查询失败时，期望非 nil 的空标签计数，得到 %v", got.Labels)
		}
	}
	checkFolderCounts(GetFolderCounts(db, "acc-a"))
	execLabelCountsSQL(t, db, `DROP TABLE message_labels`)
	checkFolderCounts(GetScopedCounts(db, " acc-a "))
}

func TestLabelCountsUseReverseIndex(t *testing.T) {
	db := newLabelCountsDB(t)
	for scope, accountID := range map[string]string{"all": "", "single": "acc-a"} {
		t.Run(scope, func(t *testing.T) { assertLabelCountsQueryPlan(t, db, accountID) })
	}
}

func assertLabelCountsQueryPlan(t *testing.T, db *sql.DB, accountID string) {
	t.Helper()
	query, args := labelCountsQuery(accountID)
	rows, err := db.Query("EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	var plan []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	details := strings.Join(plan, "\n")
	if !strings.Contains(details, "USING COVERING INDEX idx_msg_labels_label") || strings.Contains(details, "USE TEMP B-TREE") {
		t.Fatalf("标签聚合应使用反向覆盖索引且不使用临时 B-Tree：%v", plan)
	}
}
