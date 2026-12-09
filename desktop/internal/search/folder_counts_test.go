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
