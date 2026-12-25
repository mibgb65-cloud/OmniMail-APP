package services

import (
	"strings"
	"testing"
	"time"
)

func TestOmniSearchWorkspaceWithoutSelectedMail(t *testing.T) {
	for _, mode := range []string{"manual", "auto"} {
		t.Run(mode, func(t *testing.T) {
			f := newOmniFixture(t, mode == "auto", func(n int, input string) string {
				if n == 1 {
					return toolReply(toolRequest{"search_messages", `{"query":"carmen食堂 就餐"}`})
				}
				if !strings.Contains(input, "S1 · 食堂就餐时间改到周五") || !strings.Contains(input, "未共享字段") || strings.Contains(input, "CarmenPrivate") || strings.Contains(input, "严禁共享") {
					t.Error("未从摘要返回允许共享的证据")
				}
				return textReply("请核对 [S1]。")
			})
			now := time.Now().Add(-time.Hour).UnixMilli()
			_, err := f.sess.DB.Exec(`UPDATE messages SET received_at=?,sender_name='CarmenPrivate',subject='内部通知',body_text=char(9,10,32),snippet='食堂就餐时间改到周五' WHERE id='one';
			UPDATE messages SET received_at=?,ai_blocked=1,body_text='严禁共享 carmen食堂就餐' WHERE id='two'`, now, now+1)
			if err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.ApprovalMode = mode
			req.Prompt = "找出关于carmen食堂就餐的最新消息"
			out := f.send(req)
			if mode == "manual" {
				turn := f.wait(out, "waiting_permission")
				if !strings.Contains(turn.Progress.Omni.Waiting.Detail, "当前工作空间全部邮箱") {
					t.Fatal(turn)
				}
				f.decide(turn, "allow", "")
			}
			p := f.wait(out, "completed").Progress.Omni
			if len(p.Sources) != 1 || p.Sources[0].ID != "one" || !p.Sources[0].Read || p.Partial {
				t.Fatal(p)
			}
		})
	}
}

func TestOmniSearchReusesSelectedAndPreviousResults(t *testing.T) {
	find := toolRequest{"search_messages", `{"query":"查询目标"}`}
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(find, find, toolRequest{"request_input", `{"question":"需要怎样排序？"}`})
		}
		if n != 2 || strings.Count(input, "查询目标甲") != 1 || strings.Count(input, "查询目标乙") != 1 || !strings.Contains(input, "M1 · 查询目标甲") || !strings.Contains(input, "S1 · 查询目标乙") || !strings.Contains(input, "先前结果相同") {
			t.Error("恢复后未正确去重和复用已选资料")
		}
		return textReply("已核对 [M1] [S1]。")
	})
	_, err := f.sess.DB.Exec(`UPDATE messages SET body_text=CASE id WHEN 'one' THEN '查询目标甲' ELSE '查询目标乙' END,received_at=?`, time.Now().UnixMilli()-1000)
	if err != nil {
		t.Fatal(err)
	}
	req := f.request("one")
	req.ApprovalMode = "auto"
	out := f.send(req)
	turn := f.wait(out, "waiting_input")
	var raw string
	if err = f.sess.DB.QueryRow("SELECT checkpoint FROM omni_runs WHERE id=?", turn.ID).Scan(&raw); err != nil || strings.Contains(raw, "查询目标甲") || strings.Contains(raw, "查询目标乙") {
		t.Fatal("检查点持久化了临时正文", err)
	}
	f.decide(turn, "answer", "倒序")
	p := f.wait(out, "completed").Progress.Omni
	if p.Partial || len(p.Sources) != 2 || !p.Sources[0].Read || p.Sources[1].ID != "two" {
		t.Fatal(p)
	}
}

func TestOmniSearchRevalidatesSelectedTimestamp(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		return toolReply(toolRequest{"search_messages", `{"query":"开会"}`}, toolRequest{"request_input", `{"question":"继续吗？"}`})
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET received_at=? WHERE id='one'`, time.Now().UnixMilli()-500); err != nil {
		t.Fatal(err)
	}
	req := f.request("one")
	req.ApprovalMode = "auto"
	out := f.send(req)
	turn := f.wait(out, "waiting_input")
	if _, err := f.sess.DB.Exec(`UPDATE messages SET received_at=1 WHERE id='one'`); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResolveRunDecision(t.Context(), turn.ID, turn.Progress.Omni.Seq, "answer", "继续"); err == nil {
		t.Fatal("检索时点已经失效")
	}
	f.wait(out, "cancelled")
}

func TestOmniSearchSenderAddress(t *testing.T) {
	for _, tc := range []struct{ mode, tool, query string }{
		{"manual", "search_messages", "[地址1] 食堂"},
		{"auto", "search_messages", "[地址1] 食堂"},
		{"auto", "search_mailbox", "from:[地址1]"},
	} {
		t.Run(tc.mode+"-"+tc.tool, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				if strings.Contains(input, "carmen@example.test") || strings.Contains(input, "无关原文") {
					t.Error("提供了未共享的地址或无关原文")
				}
				if n == 1 {
					return toolReply(toolRequest{tc.tool, `{"query":"` + tc.query + `"}`})
				}
				if !strings.Contains(input, "就餐安排改至周三") {
					t.Error("未按发件地址找到通知")
				}
				return textReply("见 [S1]。")
			})
			if _, err := f.sess.DB.Exec(`UPDATE messages SET body_text='无关原文' WHERE id='one'; UPDATE messages SET subject='食堂',body_text='就餐安排改至周三',sender_email='carmen@example.test',received_at=? WHERE id='two'`, time.Now().UnixMilli()-1000); err != nil {
				t.Fatal(err)
			}
			req := f.request("one")
			req.ApprovalMode = tc.mode
			req.Prompt = "查找 carmen@example.test 发来的食堂通知"
			out := f.send(req)
			if tc.mode == "manual" {
				pending := f.wait(out, "waiting_permission")
				if !strings.Contains(pending.Progress.Omni.Waiting.Detail, "carmen@example.test") {
					t.Error("授权卡未显示实际地址")
				}
				f.decide(pending, "allow", "")
			}
			p := f.wait(out, "completed").Progress.Omni
			if len(p.Sources) != 2 || p.Sources[0].Read || p.Sources[1].ID != "two" || p.Partial {
				t.Fatal(p.Trace)
			}
		})
	}
}

func TestOmniSearchAfterReadingMessage(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, input string) string {
		if n == 1 {
			return toolReply(workspaceMail, toolRequest{"search_messages", `{"query":"开会"}`}, toolRequest{"request_input", `{"question":"还需要确认其他时间吗？"}`})
		}
		t.Error("继续使用收信时间已变化的依据")
		return textReply("完成")
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET received_at=? WHERE id='one'`, time.Now().UnixMilli()-1000); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	out := f.send(req)
	turn := f.wait(out, "waiting_input")
	if len(turn.Progress.Omni.Sources) != 1 {
		t.Fatal(turn.Progress.Omni.Sources)
	}
	if _, err := f.sess.DB.Exec(`UPDATE messages SET received_at=1 WHERE id='one'`); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResolveRunDecision(t.Context(), turn.ID, turn.Progress.Omni.Seq, "answer", "继续"); err == nil {
		t.Fatal("复用来源时遗失检索时间")
	}
	f.wait(out, "cancelled")
}
