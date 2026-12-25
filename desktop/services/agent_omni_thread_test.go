package services

import (
	"strings"
	"testing"
)

func TestOmniWorkspaceThreadTargetChanged(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"read_thread", `{"id":"thread"}`})
		}
		if !strings.Contains(input, "second-account-only") || strings.Contains(input, "北京时间") {
			t.Error("读取的内容超出重新核对的邮箱范围")
		}
		return textReply("已核对。")
	})
	out := f.send(f.request())
	first := f.wait(out, "waiting_permission")
	if detail := first.Progress.Omni.Waiting.Detail; !strings.Contains(detail, "《HiddenSubject》 · team@example.test（two）") || !strings.Contains(detail, "同组往来") {
		t.Fatal(detail)
	}
	_, err := f.sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
  SELECT 'b','B','B','b@example.test',provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at FROM accounts WHERE id='a';
  INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at) VALUES
  ('other','b','thread','inbox','X','x@example.test','另一个邮箱','second-account-only',3,3)`)
	if err != nil {
		t.Fatal(err)
	}
	f.decide(first, "allow", "")
	again := f.wait(out, "waiting_permission")
	if again.Progress.Omni.Seq <= first.Progress.Omni.Seq || !strings.Contains(again.Progress.Omni.Waiting.Detail, "《另一个邮箱》 · b@example.test（other）") {
		t.Fatal(again.Progress.Omni.Waiting)
	}
	f.checkCount("SELECT COUNT(*) FROM mcp_audit_logs WHERE tool_name='get_thread'", 0)
	f.decide(again, "allow", "")
	f.wait(out, "completed")
	f.checkCount("SELECT COUNT(*) FROM mcp_audit_logs WHERE tool_name='get_thread'", 1)
}
