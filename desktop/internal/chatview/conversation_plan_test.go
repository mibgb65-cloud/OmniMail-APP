package chatview

import (
	"database/sql"
	"strings"
	"testing"
)

func explainChatQuery(t *testing.T, db *sql.DB, query string, args ...any) string {
	t.Helper()
	rows, err := db.Query("EXPLAIN QUERY PLAN "+query, args...)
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

func TestConversationQueriesSeekMembershipIndexes(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `INSERT INTO contacts(id,name,email,updated_at) VALUES ('person','Alice','alice@example.test',1)`)
	idx := loadIdentityIndex(db)
	for _, peer := range []string{"group:thread", "contact:person", "email:alice@example.test"} {
		t.Run(peer, func(t *testing.T) {
			scope, err := resolveConversationScope(idx, peer)
			if err != nil {
				t.Fatal(err)
			}
			for _, accounts := range [][]string{nil, {"a"}} {
				for _, unread := range []bool{false, true} {
					query, args := scope.rowsSQL(accounts, unread)
					if unread && scope.threadID != "" {
						query, args = scope.unreadIDsSQL(accounts)
					}
					plan := explainChatQuery(t, db, query, args...)
					if strings.Contains(plan, "SCAN m USING COVERING INDEX idx_msg_chat_recent") {
						t.Fatalf("会话查询不应全扫时间索引：%s", plan)
					}
					if scope.threadID != "" {
						if !strings.Contains(plan, "SEARCH m USING INDEX idx_msg_thread (thread_id=?)") {
							t.Fatalf("线程查询未使用线程索引：%s", plan)
						}
					} else if !strings.Contains(plan, "SEARCH mp USING COVERING INDEX idx_msg_part_peer (peer_email=?)") ||
						!strings.Contains(plan, "SEARCH m USING INDEX sqlite_autoindex_messages_1 (id=?)") {
						t.Fatalf("单人会话未按参与者索引与消息主键查找：%s", plan)
					}
				}
			}
		})
	}
}

func TestLegacyDetailBenchmarkCanSeekMessagePrimaryKey(t *testing.T) {
	db := newPagingTestDB(t)
	plan := explainChatQuery(t, db, legacyBenchRowSQL(legacyBenchPeerFilter), 10_000, "alice@example.test")
	if !strings.Contains(plan, "SEARCH m USING INDEX sqlite_autoindex_messages_1 (id=?)") {
		t.Fatalf("旧详情基准未走主键点查：%s", plan)
	}
}
