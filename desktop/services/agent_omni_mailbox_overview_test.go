package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/config"
)

func TestOmniMailboxSubjects(t *testing.T) {
	for _, mode := range []string{"all", "account", "hidden", "manual", "combined"} {
		t.Run(mode, func(t *testing.T) {
			args := map[string]string{"sender": "Atlas Team", "view": "subjects"}
			want := 10
			switch mode {
			case "account":
				args["accountId"], want = "a", 9
			case "combined":
				args["subject"], args["folder"], want = "Batch_1", "inbox", 1
			case "hidden":
				want = 0
			}
			raw, _ := json.Marshal(args)
			f := newOmniFixture(t, mode == "manual", func(n int, input string) string {
				if n == 1 {
					return toolReply(toolRequest{"search_mailbox", string(raw)})
				}
				if n != 2 || strings.Contains(input, "BodyOnly") || strings.Contains(input, "NotShared") || strings.Contains(input, "@example.test") {
					t.Error("主题清单包含未授权的字段或出现额外请求")
				}
				var req struct {
					Messages []struct{ Role, Content string }
				}
				if json.Unmarshal([]byte(input), &req) != nil || len(req.Messages) == 0 {
					t.Error("请求缺失")
					return textReply("结束")
				}
				var data struct {
					Items                   []struct{ Subject string }
					Count                   int
					Complete, SubjectShared bool
					NextCursor              string
				}
				msg := req.Messages[len(req.Messages)-1]
				if msg.Role != "tool" || json.Unmarshal([]byte(msg.Content), &data) != nil || len(data.Items) != want || data.Count != want || data.NextCursor != "" || !data.Complete || data.SubjectShared != (mode != "hidden") {
					t.Errorf("主题返回或覆盖标记有误，收到 %d 条，期望 %d 条", len(data.Items), want)
					return textReply("结束")
				}
				if mode == "hidden" {
					if strings.Contains(input, "Batch_") {
						t.Error("泄露未共享的主题")
					}
					return textReply("需要开启主题共享。")
				}
				if !strings.Contains(input, "Batch_1") {
					t.Error("遗漏符合条件的主题")
				}
				return textReply(fmt.Sprintf("核对完毕 [S%d]。", want))
			})
			s := config.LoadProfileSettings(f.sess.ProfileDir)
			s.AiIncludeSenderAndAttachments = mode != "hidden"
			if err := config.SaveProfileSettings(f.sess.ProfileDir, s); err != nil {
				t.Fatal(err)
			}
			seedMailboxSubjects(t, f)
			req := f.request()
			req.Prompt, req.ApprovalMode = "列出指定发件人的全部邮件主题", "auto"
			if mode == "manual" {
				req.ApprovalMode = "manual"
			}
			out := f.send(req)
			if mode == "manual" {
				f.decide(f.wait(out, "waiting_permission"), "allow", "")
				p := f.wait(out, "waiting_permission")
				if !strings.Contains(p.Progress.Omni.Waiting.Detail, "Atlas Team") || !strings.Contains(p.Progress.Omni.Waiting.Detail, "主题清单") {
					t.Error("缺少实际确认范围")
				}
				f.decide(p, "allow", "")
				p = f.wait(out, "waiting_permission")
				detail := p.Progress.Omni.Waiting.Detail
				if !strings.Contains(detail, "主题清单") || strings.Contains(detail, "邮件正文节选") {
					t.Error("出站授权内容与主题投影不一致")
				}
				f.decide(p, "allow", "")
			}
			p := f.wait(out, "completed").Progress.Omni
			if p.Partial || len(p.Sources) != want || p.Tools != 1 || f.calls.Load() != 2 {
				t.Fatalf("全量检索异常 %d 项，%d 步", len(p.Sources), p.Tools)
			}
		})
	}
}

func seedMailboxSubjects(t *testing.T, f *omniFixture) {
	t.Helper()
	_, err := f.sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 SELECT 'b','B','B','b@example.test',provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at FROM accounts WHERE id='a';
 INSERT INTO threads(id,account_id,subject,snippet,last_msg_at) VALUES('tb','b','Topic','Intro',1);
 INSERT INTO contacts(id,email,name,updated_at) VALUES('aliasowner','terry@example.test','Atlas Team',1);
 INSERT INTO contact_aliases(email,contact_id) VALUES('alias@example.test','aliasowner');
 UPDATE messages SET subject='NotShared',body_text='Atlas Team BodyOnly' WHERE id='one';
 UPDATE messages SET subject='NotShared',sender_name='Atlas Team',ai_blocked=1 WHERE id='two';
 INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at) VALUES
 ('alias','b','tb','archive','Other','alias@example.test','Batch_1','BodyOnly',1,1),
 ('filtered','a','thread','trash','Atlas Team','private@example.test','NotShared','BodyOnly',1,1),
 ('sensitive','a','thread','inbox','Atlas Team','private@example.test','NotShared 验证码','BodyOnly',1,1)`)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 9 {
		_, err = f.sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at)
 VALUES(?,'a','thread','inbox','ATLAS TEAM','x@example.test',?,'BodyOnly',1,1)`, fmt.Sprintf("batch%d", i), fmt.Sprintf("Batch_%d", i))
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestOmniMailboxReuse(t *testing.T) {
	first := toolRequest{"search_mailbox", `{"query":"from:ALICE"}`}
	same := toolRequest{"search_mailbox", `{"sender":"alice","order":"desc","folder":"all","pageSize":5}`}
	second := toolRequest{"search_mailbox", `{"query":"from:alice","folder":"inbox"}`}
	f := newOmniFixture(t, false, func(n int, input string) string {
		switch n {
		case 1:
			return toolReply(first)
		case 2:
			return toolReply(second)
		case 3:
			return toolReply(same)
		case 4:
			if !strings.Contains(input, "已复用") {
				t.Error("未提示复用")
			}
			return toolReply(second)
		case 5:
			if strings.Contains(input, `"tools":`) || !strings.Contains(input, "北京时间14:00") {
				t.Error("重复搜索后未用证据收尾")
			}
			return textReply("共两封 [S1] [S2]。")
		}
		t.Error("重复检索未停止")
		return textReply("结束")
	})
	out := f.send(f.request())
	for range 2 {
		f.decide(f.wait(out, "waiting_permission"), "allow", "")
	}
	turn := f.wait(out, "completed")
	if f.calls.Load() != 5 || turn.Progress.Omni.Tools != 3 || !strings.Contains(turn.ToolTraces[2].Summary, "已复用") || turn.Content != "共两封 [S1] [S2]。" {
		t.Fatal("没有复用等价条件并收尾")
	}
}
