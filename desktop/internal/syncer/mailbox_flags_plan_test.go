package syncer

import (
	"database/sql"
	"strings"
	"testing"
)

func TestMailboxRecentFlagsUseCoveringIndex(t *testing.T) {
	db := unreadFixture(t, 2)
	const covering = "USING COVERING INDEX idx_msg_mb_recent"
	args := []any{"a", "a:INBOX", 2, maxFlagSyncInspect}
	for _, query := range []struct {
		sql  string
		args []any
	}{{mailboxRecentFlagsSQL, args[:3]}, {mailboxUnreadFlagsSQL, args}} {
		plan := explainMailboxFlags(t, db, query.sql, query.args...)
		if !strings.Contains(plan, covering) || strings.Contains(plan, "TEMP B-TREE") {
			t.Fatalf("标志同步子查询必须覆盖扫描且不排序：%s", plan)
		}
	}
	// 外层 UNION 允许排序去重，不能把它误判成子查询内部的 ORDER BY 排序。
	if plan := explainMailboxFlags(t, db, mailboxFlagsSQL, args...); strings.Count(plan, covering) != 2 {
		t.Fatalf("实际查询中的两个分支必须覆盖扫描：%s", plan)
	}
}

func explainMailboxFlags(t *testing.T, db *sql.DB, query string, args ...any) string {
	t.Helper()
	rows, err := db.Query(`EXPLAIN QUERY PLAN `+query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(detail + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return plan.String()
}
