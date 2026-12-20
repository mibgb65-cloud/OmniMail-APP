package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestAllBusinessSourcesReadable(t *testing.T) {
	prof, _, manager, _, _ := newTestEnv(t)
	session, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, session.DB)
	endpoint, token, _, revoke, err := manager.IssueInternalAgentLease(session, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	for _, source := range businessSources() {
		t.Run(source.Name, func(t *testing.T) {
			response, failed := callMcpTool(t, endpoint, token, "read_business_data", map[string]any{"resource": source.Name, "pageSize": 2})
			if failed {
				t.Fatalf("业务资源无法读取: %s", response)
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(response), &data); err != nil {
				t.Fatal(err)
			}
			if _, ok := data["items"].([]any); !ok {
				t.Fatalf("缺少结果列表: %s", response)
			}
		})
	}
}

func TestInternalAgentHasCompleteMailReadAccess(t *testing.T) {
	prof, _, manager, _, _ := newTestEnv(t)
	session, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, session.DB)
	if _, err := session.DB.Exec(`UPDATE messages SET folder='trash' WHERE id='m-normal';UPDATE messages SET folder='spam' WHERE id='m-priv'`); err != nil {
		t.Fatal(err)
	}
	endpoint, token, _, revoke, err := manager.IssueInternalAgentLease(session, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	for _, id := range []string{"m-normal", "m-priv", "m-otp"} {
		result, failed := callMcpTool(t, endpoint, token, "get_thread", map[string]any{"id": id})
		if failed || strings.Contains(result, "SENSITIVE_BLOCKED") {
			t.Fatalf("内置会话应可读取全部业务邮件 %s: %s", id, result)
		}
	}
	result, failed := callMcpTool(t, endpoint, token, "get_thread", map[string]any{"id": "m-otp"})
	if failed || strings.Contains(result, "839204") || !strings.Contains(result, "[REDACTED_CODE]") {
		t.Fatalf("凭据应按原有策略处理: %s", result)
	}
	result, failed = callMcpTool(t, endpoint, token, "search_messages", map[string]any{"folder": "all"})
	if failed || !strings.Contains(result, `"totalCount":5`) || !strings.Contains(result, "m-key") {
		t.Fatalf("完整邮件检索缺少记录: %s", result)
	}
	result, failed = callMcpTool(t, endpoint, token, "search_messages", map[string]any{"folder": "trash", "query": "合同"})
	if failed || !strings.Contains(result, "m-normal") || strings.Contains(result, "m-priv") {
		t.Fatalf("目录筛选异常: %s", result)
	}
}

func TestContactSearchPagesBeyondOldCaps(t *testing.T) {
	prof, _, manager, _, _ := newTestEnv(t)
	session, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, session.DB)
	tx, err := session.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 505; i++ {
		if _, err := tx.Exec(`INSERT INTO contacts(id,name,email,phone,note,updated_at) VALUES(?,?,?,?,?,1)`, fmt.Sprintf("page-%d", i), fmt.Sprintf("完整分页联系人-%d", i), fmt.Sprintf("contact%d@example.test", i), "13800000000", "完整备注"); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	endpoint, token, _, revoke, err := manager.IssueInternalAgentLease(session, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	cursor := ""
	seen := map[string]bool{}
	for {
		result, failed := callMcpTool(t, endpoint, token, "search_contacts", map[string]any{"query": "完整分页联系人", "cursor": cursor, "pageSize": 100})
		if failed {
			t.Fatal(result)
		}
		var page struct {
			Contacts   []map[string]any
			NextCursor string
		}
		if err := json.Unmarshal([]byte(result), &page); err != nil {
			t.Fatal(err)
		}
		for _, contact := range page.Contacts {
			id := contact["id"].(string)
			if seen[id] {
				t.Fatalf("重复联系人 %s", id)
			}
			seen[id] = true
			if contact["phone"] != "13800000000" || contact["note"] != "完整备注" {
				t.Fatal("联系人详细资料缺失")
			}
		}
		if page.NextCursor == "" {
			break
		}
		if page.NextCursor == cursor {
			t.Fatal("游标未推进")
		}
		cursor = page.NextCursor
	}
	if len(seen) != 505 {
		t.Fatalf("联系人应可全部续读，实际 %d", len(seen))
	}
}
