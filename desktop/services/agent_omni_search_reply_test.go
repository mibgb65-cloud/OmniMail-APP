package services

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/mcpserver"
	"omnimail/internal/outbox"
)

func TestOmniSearchReplyPreview(t *testing.T) {
	for _, tc := range []struct {
		mode     string
		selected []string
	}{
		{"manual", []string{"one"}}, {"auto", nil},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				checkOmniFields(t, input)
				if strings.Contains(input, "notice@example.test") {
					t.Error("原信地址进入模型上下文")
				}
				switch n {
				case 1:
					if !strings.Contains(input, `"name":"reply_preview"`) {
						t.Error("无已选资料时也应支持对检索结果拟回复")
					}
					return toolReply(toolRequest{"search_messages", `{"query":"testsender食堂 就餐"}`})
				case 2:
					if !strings.Contains(input, "S1 · 就餐安排调整") {
						t.Error("未返回命中结果")
					}
					return toolReply(toolRequest{"get_message", `{"mailId":"S1"}`})
				case 3:
					if !strings.Contains(input, "请回执") {
						t.Error("没有取到命中邮件的原文")
					}
					return toolReply(toolRequest{"reply_preview", `{"ref":"S1","body":"收到，我会准时到场。"}`})
				}
				return textReply("请核对回复预览 [S1]。")
			})
			_, err := f.sess.DB.Exec(`UPDATE messages SET subject='食堂通知',sender_name='TestSender',sender_email='notice@example.test',body_text=?,received_at=? WHERE id='two'`, "就餐安排调整。"+strings.Repeat("合成正文", 300)+"请回执。", time.Now().UnixMilli()-1000)
			if err != nil {
				t.Fatal(err)
			}
			req := f.request(tc.selected...)
			req.ApprovalMode = tc.mode
			req.Prompt = "找到食堂就餐的最新通知，核对原文并给我一份回复建议"
			out := f.send(req)
			if tc.mode == "manual" {
				for _, name := range []string{"search_messages", "get_message"} {
					turn := f.wait(out, "waiting_permission")
					if turn.Progress.Omni.Waiting.Kind != name {
						t.Fatal(turn.Progress.Omni.Waiting.Kind)
					}
					if detail := turn.Progress.Omni.Waiting.Detail; name == "get_message" && !strings.Contains(detail, "《食堂通知》 · team@example.test（two）") {
						t.Fatal("读取原信前没有列明检索命中的主题和邮箱", detail)
					}
					f.decide(turn, "allow", "")
				}
			}
			turn := f.wait(out, "completed")
			p := turn.Progress.Omni
			if p.Partial || len(p.Replies) != 1 || p.Replies[0].Ref != "S1" || p.Replies[0].MailID != "two" || p.Tools != 3 || p.Calls != 4 {
				t.Fatal("回复未绑定检索命中的原信", p.Trace)
			}
			f.checkCount("SELECT count(*) FROM drafts", 0)
			act := func(op string) (string, error) {
				reply, err := f.svc.OmniReplyAction(t.Context(), f.sess.Meta.ID, turn.ID, "S1", op, "核对后的正文")
				return reply.DraftID, err
			}
			id, err := act("save")
			if err != nil {
				t.Fatal(err)
			}
			draft, err := outbox.GetDraft(f.sess.DB, id)
			if err != nil || draft.AccountID != "a" || draft.ReplyToMailID != "two" || len(draft.To) != 1 || draft.To[0] != "TestSender <notice@example.test>" || draft.Body != "核对后的正文" {
				t.Fatal("预览保存到了错误的原信或收件人", err)
			}
			if again, err := act("save"); err != nil || again != id {
				t.Fatal("保存重试生成了另一份草稿", err)
			}
			f.checkCount("SELECT count(*) FROM drafts", 1)
			if tc.mode == "manual" {
				reply, err := f.svc.OmniReplyAction(t.Context(), f.sess.Meta.ID, turn.ID, "S1", "send", "")
				if err != nil || reply.State != mcpserver.ApprovalPending || reply.DraftID != id {
					t.Fatal("未进入既有发送审批", err)
				}
			} else {
				if _, err := f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='two'`); err != nil {
					t.Fatal(err)
				}
				if _, err := act("send"); err == nil {
					t.Fatal("已撤权的检索邮件仍能申请发送")
				}
			}
			f.checkCount("SELECT COUNT(*) FROM outbox_jobs", 0)
		})
	}
}
