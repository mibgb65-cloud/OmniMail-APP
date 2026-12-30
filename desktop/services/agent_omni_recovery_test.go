package services

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOmniToolArgumentRecovery(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","pageSize":50}`})
		case 2:
			var request struct {
				Messages []struct{ Role, Content string }
			}
			_ = json.Unmarshal([]byte(input), &request)
			if len(request.Messages) < 2 {
				t.Error("模型请求缺少纠错上下文")
				return textReply("停止")
			}
			feedback := request.Messages[1].Content
			for _, want := range []string{"search_mailbox", "pageSize", "maximum", "5"} {
				if !strings.Contains(feedback, want) {
					t.Errorf("纠错上下文缺少 %s", want)
				}
			}
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc","pageSize":1}`})
		default:
			if !strings.Contains(input, "S1 · mail id=one") || strings.Contains(input, "S2 · mail") {
				t.Error("未直接找到最早的邮件")
			}
			return textReply("最早邮件见 [S1]。")
		}
	})
	req := f.request()
	req.ApprovalMode, req.Prompt = "auto", "指定邮箱中最早的邮件是什么"
	turn := f.wait(f.send(req), "completed")
	traces := turn.ToolTraces
	if len(traces) != 2 || traces[0].ToolName != "search_mailbox" || traces[0].Status != "invalid" || traces[1].Status != "allowed" {
		t.Fatalf("纠错记录未保留工具和状态 %+v", traces)
	}
	if !strings.Contains(traces[0].Summary, "pageSize") || !strings.Contains(traces[0].Summary, "maximum=5") {
		t.Error("未解释具体参数限制")
	}
	if f.calls.Load() != 3 {
		t.Fatal("模型调用次数异常")
	}
}

func TestOmniMailboxOldestPaging(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc","pageSize":1}`})
		}
		var request struct {
			Messages []struct{ Role, Content string }
		}
		if json.Unmarshal([]byte(input), &request) != nil || len(request.Messages) == 0 {
			t.Error("缺少模型请求")
			return textReply("停止")
		}
		last := request.Messages[len(request.Messages)-1]
		var page struct {
			Items      []struct{ ID string }
			NextCursor string
		}
		if last.Role != "tool" || json.Unmarshal([]byte(last.Content), &page) != nil || len(page.Items) != 1 {
			t.Error("有序结果缺失")
			return textReply("停止")
		}
		if n == 2 {
			if page.Items[0].ID != "one" || page.NextCursor == "" {
				t.Error("第一页排序或游标错误")
			}
			args, _ := json.Marshal(map[string]any{"accountId": "a", "order": "asc", "pageSize": 1, "cursor": page.NextCursor})
			return toolReply(toolRequest{"search_mailbox", string(args)})
		}
		if page.Items[0].ID != "two" || page.NextCursor != "" {
			t.Error("相同时间的邮件续页有遗漏或重复")
		}
		return textReply("已核对 [S1] [S2]。")
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET received_at=1`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	p := f.wait(f.send(req), "completed").Progress.Omni
	if p.Partial || p.Tools != 2 {
		t.Fatalf("有序检索未完成 %+v", p.Trace)
	}
}

func TestOmniInvalidArgumentsStopWithoutProgress(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		args, _ := json.Marshal(map[string]any{"pageSize": n + 5})
		return toolReply(toolRequest{"search_mailbox", string(args)})
	})
	req := f.request()
	req.ApprovalMode = "auto"
	turn := f.wait(f.send(req), "completed")
	if !turn.Progress.Omni.Partial || f.calls.Load() != 3 || turn.Progress.Omni.Tools != 2 || !strings.Contains(turn.Content, "连续工具请求未能通过校验") {
		t.Fatalf("变化的无效参数未能及时停止 %+v", turn)
	}
}
