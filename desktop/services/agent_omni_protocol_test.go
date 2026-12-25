package services

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOmniStopsDuringLongTask(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	finish := sync.OnceFunc(func() { close(release) })
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 7 {
			close(started)
			<-release
			return toolReply(previewFirst)
		}
		return toolReply(toolRequest{"read_selected_mail", fmt.Sprintf(`{"ref":"M1","offset":%d}`, n)})
	})
	defer finish()
	out := f.send(f.request("one"))
	select {
	case <-started:
	case <-time.After(6 * time.Second):
		t.Fatal("没有到达第七次请求")
	}
	if err := f.svc.CancelTurn(out.AssistantTurn.ID); err != nil {
		t.Fatal(err)
	}
	finish()
	turn := f.wait(out, "cancelled")
	if f.calls.Load() != 7 || turn.Progress.Omni.Tools != 6 || len(turn.Progress.Omni.Replies) != 0 {
		t.Fatal("停止后仍执行了工具", turn)
	}
}

func TestOmniContinuesAcrossLongToolSequence(t *testing.T) {
	readAt := func(offset int) toolRequest {
		return toolRequest{"read_selected_mail", fmt.Sprintf(`{"ref":"M1","offset":%d}`, offset)}
	}
	f := newOmniFixture(t, false, func(n int, in string) string {
		if !strings.Contains(in, `"tools"`) {
			t.Error("长任务中工具目录消失")
		}
		switch n {
		case 1:
			return toolReply(readAt(0), readAt(1), readAt(2), readAt(3), readAt(4))
		case 7:
			return toolReply(toolRequest{"request_input", `{"question":"需要附上说明吗？"}`})
		case 9:
			if !strings.Contains(in, "附简要说明") {
				t.Error("恢复后丢失用户补充")
			}
			return textReply("依据 [M1] 完成核对。")
		}
		return toolReply(readAt(n % 2))
	})
	out := f.send(f.request("one"))
	turn := f.wait(out, "waiting_input")
	f.decide(turn, "answer", "附简要说明")
	turn = f.wait(out, "completed")
	p := turn.Progress.Omni
	if p.Partial || p.Calls != 9 || p.Tools != 12 || f.calls.Load() != 9 || turn.Content != "依据 [M1] 完成核对。" {
		t.Fatal(turn)
	}
}

func TestOmniTextOnlyService(t *testing.T) {
	for _, mode := range []string{"json", "events", "truncated", "unexpected tool", "tool fragments"} {
		t.Run(mode, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, in string) string {
				if n == 1 {
					if !strings.Contains(in, `"tools"`) || strings.Contains(in, "北京时间") {
						t.Error("首次请求应只声明工具和引用")
					}
					return textReply("准备阅读邮件")
				}
				if n != 2 || strings.Contains(in, `"tools"`) || !strings.Contains(in, "北京时间") {
					t.Error("文本模式请求异常")
				}
				switch mode {
				case "json":
					return textReply("已阅读 [M1]")
				case "events":
					return "data: {\"choices\":[{\"delta\":{\"content\":\"已阅读 [M1]\"}}]}\n\ndata: [DONE]\n\n"
				case "truncated":
					return `data: {"choices":[{"delta":{"content":"不完整"}}]}`
				case "tool fragments":
					return `data: {"choices":[{"delta":{"content":"部分内容","tool_calls":[{}]}}]}` + "\n\ndata: [DONE]\n"
				}
				return toolReply(readFirst)
			})
			out := f.send(f.request("one"))
			expected := "failed"
			if mode == "events" || mode == "json" {
				expected = "completed"
			}
			turn := f.wait(out, expected)
			if f.calls.Load() != 2 || turn.Progress.Omni.Mode != "text" || turn.Progress.Omni.Tools != 0 || (expected == "completed" && turn.Content != "已阅读 [M1]") {
				t.Fatal(turn)
			}
		})
	}
}

func TestOmniInvalidToolLoop(t *testing.T) {
	f := newOmniFixture(t, false, func(_ int, in string) string {
		if strings.Contains(in, "北京时间") {
			t.Error("重复字段导致读取邮件")
		}
		return toolReply(toolRequest{"read_selected_mail", `{"ref":"M1","ref":"M1","offset":0}`})
	})
	turn := f.wait(f.send(f.request("one")), "completed")
	if !turn.Progress.Omni.Partial || turn.Progress.Omni.Tools != 2 || f.calls.Load() != 3 || turn.Progress.Omni.Sources[0].Read {
		t.Fatal(turn)
	}
}

func TestOmniSkillsRequireEvidence(t *testing.T) {
	for _, skill := range []string{"schedule", "reply-with-library", "reply-with-kb"} {
		t.Run(skill, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, _ string) string {
				if n == 1 {
					return toolReply(readFirst, previewFirst)
				}
				return textReply("请补充资料。")
			})
			req := f.request("one")
			req.SkillID = skill
			turn := f.wait(f.send(req), "completed")
			if len(turn.Progress.Omni.Replies) != 0 || len(turn.ToolTraces) != 2 || turn.ToolTraces[1].Status != "error" {
				t.Fatal(turn)
			}
		})
	}
}
