package services

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestOmniSentFolderAnswer(t *testing.T) {
	const answer = "原信位于“已发送”文件夹，正文是产品明细 [S1]。"
	f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, _ string) {
		if n == 1 {
			fmt.Fprint(w, toolReply(toolRequest{"search_mailbox", `{"folder":"sent","pageSize":1}`}))
			return
		}
		sendSSE(w, fmt.Sprintf(`{"choices":[{"delta":{"content":%q},"finish_reason":"stop"}]}`, answer))
		sendSSE(w, "[DONE]")
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET folder='sent',body_text='产品明细' WHERE id='one'`); err != nil {
		t.Fatal(err)
	}
	events := f.streamEvents()
	req := f.request()
	req.Prompt, req.ApprovalMode = "那封邮件在哪里，正文是什么？", "auto"
	turn := f.wait(f.send(req), "completed")
	if first := nextReply(t, events); first.status != "running" || first.text != answer || turn.Content != answer || turn.Progress.Omni.Partial || f.calls.Load() != 2 {
		t.Fatalf("文件夹名触发了写入回执保护 %v %q", first, turn.Content)
	}
}

func TestOmniReadAnswerReview(t *testing.T) {
	for _, scenario := range []string{"corrected", "repeated", "tool", "manual", "mixed"} {
		t.Run(scenario, func(t *testing.T) {
			f := newOmniFixture(t, scenario == "manual", func(n int, input string) string {
				switch n {
				case 1:
					if scenario == "mixed" {
						return toolReply(toolRequest{"search_mailbox", `{"folder":"sent","pageSize":1}`})
					}
					return toolReply(readFirst)
				case 2:
					if scenario == "mixed" {
						return textReply("原信在“已发送”文件夹 [M1]。我已发送新邮件。")
					}
					return textReply("我已经发送邮件。见 [M1]。")
				case 3:
					if strings.Contains(input, `"tools":`) || !strings.Contains(input, "北京时间14:00开会") || !strings.Contains(input, "仅根据本次已核对") {
						t.Error("复核应只用已获准证据生成回答")
					}
					if scenario == "tool" {
						return toolReply(toolRequest{"create_draft", `{"body":"不应创建"}`})
					}
					if scenario == "repeated" {
						return textReply("邮件已发送。")
					}
					return textReply("会议时间为北京时间14:00 [M1]。")
				}
				t.Error("重复复核")
				return textReply("停止")
			})
			req := f.request("one")
			req.Prompt = "会议什么时候开始？"
			if scenario == "mixed" {
				req.ApprovalMode = "auto"
				if _, err := f.sess.DB.Exec(`UPDATE messages SET folder='sent' WHERE id='one'`); err != nil {
					t.Fatal(err)
				}
			}
			out := f.send(req)
			if scenario == "manual" {
				for range 3 {
					pending := f.wait(out, "waiting_permission")
					if pending.Progress.Omni.Waiting.Kind != "model" {
						t.Fatal("未经确认重试或重复读信")
					}
					f.decide(pending, "allow", "")
				}
			}
			turn := f.wait(out, "completed")
			partial := scenario == "repeated" || scenario == "tool"
			if f.calls.Load() != 3 || turn.Progress.Omni.Tools != 1 || turn.Progress.Omni.Partial != partial || strings.Contains(turn.Content, "已发送") || strings.Contains(turn.Content, "发件箱") {
				t.Fatalf("只读复核结果有误 %d %q", f.calls.Load(), turn.Content)
			}
			if !partial && turn.Content != "会议时间为北京时间14:00 [M1]。" {
				t.Fatal("复核后未返回读信答案")
			}
			f.checkCount("SELECT COUNT(*) FROM drafts", 0)
			f.checkCount("SELECT COUNT(*) FROM outbox_jobs", 0)
		})
	}
}

func TestOmniStalledReadSummary(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(readFirst)
		}
		if n <= 4 {
			return toolReply(toolRequest{"read_selected_mail", `{"ref":"M99","offset":0}`})
		}
		if n != 5 || strings.Contains(input, `"tools":`) || !strings.Contains(input, "北京时间14:00开会") {
			t.Error("连续无效请求后应仅用已核对的证据收尾一次")
		}
		return textReply("已查到会议时间为北京时间14:00 [M1]。")
	})
	req := f.request("one")
	req.Prompt = "会议时间是什么？"
	turn := f.wait(f.send(req), "completed")
	if !turn.Progress.Omni.Partial || turn.Progress.Omni.Tools != 3 || f.calls.Load() != 5 || !strings.Contains(turn.Content, "北京时间14:00 [M1]") {
		t.Fatal("已读取的结果未保留", turn.Content)
	}
}
