package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/config"
)

func TestOmniMailboxBatchKeywords(t *testing.T) {
	cases := []struct {
		name, args string
		want       int
	}{
		{"overlap", `{"keywords":["Atlas Team","ATLAS TEAM","alias","other"],"field":"sender","view":"subjects"}`, 10},
		{"subject", `{"keywords":["Batch_1","Batch_3","Batch_7"],"field":"subject","match":"any","view":"subjects"}`, 4},
		{"intersection", `{"keywords":["Batch","_1"],"match":"all","field":"subject","sender":"Atlas Team","view":"subjects"}`, 2},
		{"literal", `{"keywords":["Batch%","_4"],"field":"subject","view":"subjects"}`, 1},
		{"phrase", `{"keywords":["no match","Atlas Team BodyOnly"],"field":"any"}`, 1},
		{"recipient", `{"keywords":["person-aa","person-bb"],"field":"recipient","view":"subjects"}`, 1},
		{"address", `{"keywords":["[地址1]","unmatched"],"field":"sender","view":"subjects"}`, 1},
		{"empty", `{"keywords":["no such name","unknown"],"field":"sender","view":"subjects"}`, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				if n == 1 {
					return toolReply(toolRequest{"search_mailbox", tc.args})
				}
				if strings.Contains(input, "alias@example.test") || strings.Contains(input, "person-bb@example.test") {
					t.Error("泄露了本机地址")
				}
				return textReply("已汇总。")
			})
			seedMailboxSubjects(t, f)
			setSubjectSharing(t, f)
			if _, err := f.sess.DB.Exec(`UPDATE messages SET cc_json='["person-bb@example.test"]' WHERE id='batch0'`); err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.ApprovalMode, req.Prompt = "auto", "查询 alias@example.test 相关邮件"
			p := f.wait(f.send(req), "completed").Progress.Omni
			if len(p.Sources) != tc.want || p.Tools != 1 || p.Partial || p.Trace[0].Status != "allowed" || !strings.Contains(p.Trace[0].Summary, "已查完") {
				t.Fatalf("期望 %d 封，实际 %d，步骤 %v", tc.want, len(p.Sources), p.Trace)
			}
		})
	}
}

func setSubjectSharing(t *testing.T, f *omniFixture) {
	t.Helper()
	s := config.LoadProfileSettings(f.sess.ProfileDir)
	s.AiIncludeSenderAndAttachments = true
	if err := config.SaveProfileSettings(f.sess.ProfileDir, s); err != nil {
		t.Fatal(err)
	}
}

func TestOmniMailboxSubjectPages(t *testing.T) {
	const args = `"keywords":["article","article-1"],"field":"subject","order":"asc","view":"subjects"`
	var ids []string
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_mailbox", "{" + args + "}"})
		}
		var req struct {
			Messages []struct{ Role, Content string }
		}
		if json.Unmarshal([]byte(input), &req) != nil || len(req.Messages) == 0 {
			t.Error("未收到检索数据")
			return textReply("停止")
		}
		msg := req.Messages[len(req.Messages)-1]
		var page struct {
			Items             []struct{ ID, Subject, Ref string }
			Complete, HasMore bool
			NextCursor        string
		}
		if n > 6 || msg.Role != "tool" || json.Unmarshal([]byte(msg.Content), &page) != nil || len(page.Items) == 0 || page.Complete == page.HasMore || page.HasMore != (page.NextCursor != "") || len(msg.Content) > 24<<10 {
			t.Error("清单分页信息异常")
			return textReply("停止")
		}
		for _, row := range page.Items {
			if row.ID != fmt.Sprintf("item-%03d", len(ids)) || row.Ref != fmt.Sprintf("S%d", len(ids)+1) || !strings.HasPrefix(row.Subject, "article-") {
				t.Error("分页重复或顺序有误")
			}
			ids = append(ids, row.ID)
		}
		if page.HasMore {
			return toolReply(toolRequest{"search_mailbox", fmt.Sprintf(`{%s,"cursor":%q}`, args, page.NextCursor)})
		}
		return textReply("已核对 [S108]。")
	})
	setSubjectSharing(t, f)
	for i := range 108 {
		subject := fmt.Sprintf("article-%d", i)
		if i < 11 {
			subject += strings.Repeat("材", 800)
		}
		if _, err := f.sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_email,subject,body_text,sent_at,received_at) VALUES(?,'a','thread','inbox','sample@example.test',?,'BodyOnly',1,1)`, fmt.Sprintf("item-%03d", i), subject); err != nil {
			t.Fatal(err)
		}
	}
	req := f.request()
	req.ApprovalMode = "auto"
	p := f.wait(f.send(req), "completed").Progress.Omni
	if p.Partial || p.Tools < 2 || len(p.Sources) != 108 {
		t.Fatalf("清单被截断 %d %d", p.Tools, len(p.Sources))
	}
}

func TestOmniMailboxReadReuse(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"get_message", `{"mailId":"one","limit":4}`})
		case 2:
			return toolReply(toolRequest{"get_message", `{"mailId":"S1","limit":4,"offset":0}`})
		case 3:
			return toolReply(toolRequest{"get_message", `{"mailId":"S1","limit":4,"offset":4}`})
		}
		return textReply("核实 [S1]。")
	})
	out := f.send(f.request())
	for range 2 {
		f.decide(f.wait(out, "waiting_permission"), "allow", "")
	}
	p := f.wait(out, "completed").Progress.Omni
	if p.Partial || p.Tools != 3 || !strings.Contains(p.Trace[1].Summary, "已复用") || strings.Contains(p.Trace[2].Summary, "已复用") {
		t.Fatal("重复读取和续读混淆", p.Trace)
	}
}
