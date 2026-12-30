package services

import (
	"strings"
	"testing"
)

// 先从同主题清单列出邮件，再用不带编号的自然语言提问；模型只在歧义时请求选择。本地候选不进入模型输入。
func TestOmniMailChoice(t *testing.T) {
	for _, mode := range []string{"read", "retry", "skip", "deny-read", "conflict", "group"} {
		t.Run(mode, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				if strings.Contains(input, "HiddenSubject") || strings.Contains(input, "1970-01-01") || strings.Contains(input, "1969-12-31") {
					t.Error("本地候选主题或时间进入了模型输入")
				}
				switch n {
				case 1:
					return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc"}`})
				case 2:
					return textReply("两封邮件 [S1] 和 [S2]。")
				case 3:
					if !strings.Contains(input, "S1 · mail id=one") || !strings.Contains(input, "S2 · mail id=two") {
						t.Error("未自动带入候选邮件")
					}
					if refs := omniFocus(t, input); len(refs) != 2 || refs[0] != "S1" || refs[1] != "S2" {
						t.Errorf("候选焦点错误: %v", refs)
					}
					if mode == "group" {
						return textReply("请补充范围。")
					}
					return toolReply(toolRequest{"request_input", `{"question":"你指的是哪封邮件？"}`})
				case 4:
					if strings.Contains(input, "id=one") || !strings.Contains(input, "S2 · mail id=two") {
						t.Error("未聚焦已选中的邮件")
					}
					if refs := omniFocus(t, input); len(refs) != 1 || refs[0] != "S2" {
						t.Errorf("确认后的焦点错误: %v", refs)
					}
					if mode == "conflict" {
						return toolReply(toolRequest{"get_message", `{"mailId":"S1"}`})
					}
					return toolReply(toolRequest{"get_message", `{"mailId":"S2"}`})
				case 5:
					if mode == "deny-read" {
						if strings.Contains(input, "改到北京时间15:00") {
							t.Error("拒绝后仍向模型提供了正文")
						}
						return textReply("已跳过。")
					}
					if !strings.Contains(input, "改到北京时间15:00") || strings.Contains(input, "2027年1月12日北京时间14:00") {
						t.Error("未读取选中的邮件")
					}
					return textReply("核对完成。")
				case 6:
					if strings.Contains(input, "id=one") || !strings.Contains(input, "S2 · mail id=two") {
						t.Error("后续追问丢失选择")
					}
					if refs := omniFocus(t, input); len(refs) != 1 || refs[0] != "S2" {
						t.Errorf("后续追问焦点错误: %v", refs)
					}
					return toolReply(toolRequest{"get_message", `{"mailId":"S2"}`})
				case 7:
					if !strings.Contains(input, "改到北京时间15:00") {
						t.Error("后续追问未重新读取")
					}
					return textReply("核对完成。")
				}
				return textReply("核对完成。")
			})
			req := f.request()
			req.Prompt, req.ApprovalMode = "列出邮件", "auto"
			first := f.send(req)
			f.wait(first, "completed")
			req.SessionID, req.Prompt = first.Session.ID, "它是什么时候发的？"
			if mode == "deny-read" {
				req.ApprovalMode = "manual"
			}
			if mode == "group" {
				req.Prompt = "整理这组邮件"
			}
			out := f.send(req)
			if mode == "group" {
				turn := f.wait(out, "completed")
				if f.calls.Load() != 3 || turn.Content != "请补充范围。" {
					t.Fatal("整组追问不应触发单封确认")
				}
				return
			}
			p := f.wait(out, "waiting_input")
			detail := p.Progress.Omni.Waiting.Detail
			epoch := strings.Contains(detail, "1970-01-01") || strings.Contains(detail, "1969-12-31")
			if !strings.Contains(detail, "S1 HiddenSubject") || !strings.Contains(detail, "S2 HiddenSubject") || !epoch || f.calls.Load() != 3 {
				t.Fatal("未先展示本地候选或收信时间", detail)
			}
			if mode == "skip" {
				f.decide(p, "deny", "")
				f.wait(out, "completed")
				if f.calls.Load() != 3 {
					t.Fatal("跳过后仍在请求模型")
				}
				return
			}
			if mode == "retry" {
				f.decide(p, "answer", "【S99】")
				p = f.wait(out, "waiting_input")
				if !strings.Contains(p.Progress.Omni.Waiting.Detail, "找不到") || f.calls.Load() != 3 {
					t.Fatal("无效编号应在本地重新询问")
				}
			}
			f.decide(p, "answer", "【s2】")
			if mode == "conflict" {
				turn := f.wait(out, "completed")
				if f.calls.Load() != 4 || !strings.Contains(turn.Content, "不一致") {
					t.Fatal("不应读取与选择冲突的原信")
				}
				return
			}
			if mode == "deny-read" {
				perm := f.wait(out, "waiting_permission")
				if perm.Progress.Omni.Waiting.Kind != "get_message" {
					t.Fatalf("未确认 get_message: %s", perm.Progress.Omni.Waiting.Kind)
				}
				f.decide(perm, "deny", "")
				turn := f.wait(out, "completed")
				if f.calls.Load() != 5 || turn.Content != "已跳过。" || len(turn.Progress.Omni.Trace) != 2 || turn.Progress.Omni.Trace[1].Status != "denied" {
					t.Fatal("拒绝读取后应直接说明已跳过", turn.Progress.Omni.Trace)
				}
				return
			}
			turn := f.wait(out, "completed")
			if f.calls.Load() != 5 || turn.Content != "核对完成。" {
				t.Fatal("单封追问未完成")
			}
			req.Prompt = "那它后来怎么改的？"
			turn = f.wait(f.send(req), "completed")
			if f.calls.Load() != 7 || turn.Content != "核对完成。" {
				t.Fatal("后续追问丢失选择")
			}
		})
	}
}

func TestOmniAmbiguousPriorSubject(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"search_mailbox", `{"subject":"同主题","view":"subjects"}`})
		case 2:
			return textReply("[S1] 和 [S2]。")
		case 3:
			return toolReply(readFirst)
		case 4:
			return textReply("[M1]。")
		}
		t.Error("同名邮件应先澄清目标")
		return textReply("未确认。")
	})
	setSubjectSharing(t, f)
	if _, err := f.sess.DB.Exec(`UPDATE messages SET subject='同主题';
 INSERT INTO messages(id,account_id,thread_id,folder,subject,body_text,sent_at,received_at)
 VALUES ('third','a','thread','inbox','无关邮件','其他内容',3,3)`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt, req.ApprovalMode = "查同主题", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	req = f.request("third")
	req.Prompt, req.SessionID, req.ApprovalMode = "看这个", first.Session.ID, "auto"
	f.wait(f.send(req), "completed")
	req = f.request()
	req.Prompt, req.SessionID, req.ApprovalMode = "帮我读一下《同主题》", first.Session.ID, "auto"
	out := f.send(req)
	p := f.wait(out, "waiting_input")
	if detail := p.Progress.Omni.Waiting.Detail; strings.Count(detail, "同主题") != 2 || strings.Contains(detail, "无关邮件") {
		t.Fatal("候选应指向上次讨论的同名邮件")
	}
	f.decide(p, "deny", "")
	f.wait(out, "completed")
}
