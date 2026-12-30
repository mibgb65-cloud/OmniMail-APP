package services

import (
	"fmt"
	"strings"
	"testing"
)

func TestOmniPartialSubjectFocus(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc"}`})
		case 2:
			return textReply("已列出 [S1] 和 [S2]。")
		case 3:
			if refs := omniFocus(t, input); len(refs) != 1 || refs[0] != "S1" {
				t.Fatalf("部分主题未定位到唯一邮件: %v", refs)
			}
			if !strings.Contains(input, "S1 · mail id=one") || strings.Contains(input, "id=two") {
				t.Fatal("定位后未聚焦目标或带入其他候选")
			}
			return textReply("已定位。")
		}
		t.Error("多余请求")
		return textReply("收到。")
	})
	setSubjectSharing(t, f)
	if _, err := f.sess.DB.Exec(`UPDATE messages SET subject='十月考勤统计' WHERE id='one';
 UPDATE messages SET subject='报销通知' WHERE id='two'`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt, req.ApprovalMode = "列出邮件", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	req = f.request()
	req.SessionID, req.Prompt = first.Session.ID, "跳转考勤"
	turn := f.wait(f.send(req), "completed")
	if turn.Content != "已定位。" {
		t.Fatal(turn.Content)
	}
}

func TestOmniPartialSubjectGroupStaysMultiple(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc"}`})
		case 2:
			return textReply("两封 [S1] 和 [S2]。")
		case 3:
			if refs := omniFocus(t, input); len(refs) != 2 || refs[0] != "S1" || refs[1] != "S2" {
				t.Fatalf("整组追问应保留多封候选: %v", refs)
			}
			if !strings.Contains(input, "S1 · mail id=one") || !strings.Contains(input, "S2 · mail id=two") {
				t.Fatal("整组追问丢失候选资料")
			}
			return textReply("已总结。")
		}
		t.Error("多余请求")
		return textReply("收到。")
	})
	setSubjectSharing(t, f)
	if _, err := f.sess.DB.Exec(`UPDATE messages SET subject='十月考勤统计' WHERE id='one';
 UPDATE messages SET subject='十一月考勤汇总' WHERE id='two'`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt, req.ApprovalMode = "列出邮件", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	req = f.request()
	req.SessionID, req.Prompt = first.Session.ID, "总结考勤邮件"
	turn := f.wait(f.send(req), "completed")
	if turn.Content != "已总结。" || f.calls.Load() != 3 {
		t.Fatal(turn.Content)
	}
}

func TestOmniBroadAutoFocusCleared(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc","view":"subjects"}`})
		case 2:
			var refs []string
			for i := 1; i <= 9; i++ {
				refs = append(refs, fmt.Sprintf("[S%d]", i))
			}
			return textReply("清单：" + strings.Join(refs, " "))
		case 3:
			if refs := omniFocus(t, input); len(refs) != 0 {
				t.Fatalf("大量引用不应全部列为优先核对: %v", refs)
			}
			if parts, _ := omniPayload(t, input)["资料"].([]any); len(parts) != 0 {
				t.Fatalf("无唯一焦点时不应堆入旧的整批候选: %v", parts)
			}
			return textReply("请告知目标。")
		}
		t.Error("多余请求")
		return textReply("收到。")
	})
	for i := range 7 {
		if _, err := f.sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,subject,body_text,sent_at,received_at)
 VALUES(?,'a','thread','inbox',?,?,?,?)`, fmt.Sprintf("extra%d", i), fmt.Sprintf("通知 %d", i), "额外内容", 3+i, 3+i); err != nil {
			t.Fatal(err)
		}
	}
	setSubjectSharing(t, f)
	if _, err := f.sess.DB.Exec(`UPDATE messages SET subject='无关邮件一' WHERE id='one';
 UPDATE messages SET subject='无关邮件二' WHERE id='two'`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt, req.ApprovalMode = "列出邮件", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	req = f.request()
	req.SessionID, req.Prompt = first.Session.ID, "跳转考勤"
	turn := f.wait(f.send(req), "completed")
	if turn.Content != "请告知目标。" {
		t.Fatal(turn.Content)
	}
}
