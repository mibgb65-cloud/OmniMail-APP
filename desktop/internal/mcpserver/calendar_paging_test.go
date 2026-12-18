package mcpserver

import (
	"encoding/json"
	"testing"
)

func TestCalendarReadPagesAfterAccountFilter(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	_, err = sess.DB.Exec(`INSERT INTO calendar_events(uid,account_id,title,start_at,end_at,completed_at,updated_at) VALUES
 ('a','acc-priv','另一账号',100,200,0,10),('b','acc-work','完成任务',200,300,288,10),('c','acc-work','后续任务',300,400,0,10)`)
	if err != nil {
		t.Fatal(err)
	}
	url, key, _, closeLease, err := mgr.IssueInternalAgentLease(sess, "codex")
	if err != nil {
		t.Fatal(err)
	}
	defer closeLease()
	args := map[string]any{"startAtMs": 1, "endAtMs": 8640000000, "pageSize": 1, "accountId": "acc-work"}
	for i, id := range []string{"b", "c"} {
		raw, bad := callMcpTool(t, url, key, "list_calendar_events", args)
		var data struct {
			Events     []mcpCalendarEventDTO
			NextCursor string
			HasMore    bool
		}
		if bad || json.Unmarshal([]byte(raw), &data) != nil || len(data.Events) != 1 || data.Events[0].UID != id || data.HasMore != (i == 0) {
			t.Fatalf("日程分页错误 %s", raw)
		}
		if i == 0 && data.Events[0].CompletedAtMs != 288 {
			t.Fatal("缺少完成状态")
		}
		args["cursor"] = data.NextCursor
	}
}
