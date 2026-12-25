package services

import (
	"strings"
	"testing"
)

func TestOmniWorkspaceAddressTokens(t *testing.T) {
	for _, source := range []string{"answer", "contact", "unresolved", "expired"} {
		t.Run(source, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				if strings.Contains(input, "@example.test") {
					t.Error("模型收到了邮箱地址")
				}
				switch n {
				case 1:
					if source == "contact" {
						return toolReply(toolRequest{"search_contacts", `{"query":"项目联系人"}`})
					}
					if source == "unresolved" {
						return toolReply(toolRequest{"create_draft", `{"mode":"new","to":["[REDACTED_EMAIL]"],"body":"测试"}`})
					}
					return toolReply(toolRequest{"request_input", `{"question":"请补充收件人"}`})
				case 2:
					if source != "unresolved" {
						if !strings.Contains(input, "[地址2]") {
							t.Error("补充地址未生成代号")
						}
						return toolReply(toolRequest{"create_draft", `{"mode":"new","to":["[地址2]"],"cc":["[地址1]"],"body":"测试"}`})
					}
				}
				return textReply("已核对。")
			})
			if _, err := f.sess.DB.Exec(`INSERT INTO contacts(id,name,email,updated_at) VALUES('person','项目联系人','final@example.test',1)`); err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.Prompt = "给项目联系人创建邮件，抄送 copy@example.test"
			out := f.send(req)
			switch source {
			case "answer", "expired":
				f.decide(f.wait(out, "waiting_input"), "answer", "发给 final@example.test")
			case "contact":
				f.decide(f.wait(out, "waiting_permission"), "allow", "")
			case "unresolved":
				f.wait(out, "completed")
				f.checkCount("SELECT COUNT(*) FROM drafts", 0)
				return
			}
			pending := f.wait(out, "waiting_permission")
			if !strings.Contains(pending.Progress.Omni.Waiting.Detail, "final@example.test") {
				t.Fatal("确认卡未能定位地址")
			}
			if source == "expired" {
				f.svc.omniReads.Clear()
			}
			f.decide(pending, "allow", "")
			f.wait(out, "completed")
			if source == "expired" {
				f.checkCount("SELECT COUNT(*) FROM drafts", 0)
				return
			}
			f.checkCount(`SELECT COUNT(*) FROM drafts WHERE to_json LIKE '%final@example.test%' AND cc_json LIKE '%copy@example.test%'`, 1)
			f.checkCount("SELECT COUNT(*) FROM omni_runs WHERE memory<>'' OR checkpoint LIKE '%final@example.test%'", 0)
		})
	}
}
