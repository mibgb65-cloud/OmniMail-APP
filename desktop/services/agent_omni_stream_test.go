package services

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/events"
)

type streamUpdate struct {
	status, text   string
	step, fragment int
}

func (f *omniFixture) streamEvents() <-chan streamUpdate {
	bus := events.NewBus()
	f.svc.bus = bus
	updates := make(chan streamUpdate, 64)
	bus.Subscribe(func(name string, data any) {
		if name != events.AgentTurnDelta {
			return
		}
		ev := data.(events.AgentTurnDeltaPayload)
		p := ev.Progress.(agentharness.CodexProgress).Omni
		if p != nil && ev.ContentSnapshot != nil {
			updates <- streamUpdate{ev.Status, *ev.ContentSnapshot, p.Seq, p.StreamSeq}
		}
	})
	return updates
}

func nextReply(t *testing.T, updates <-chan streamUpdate) streamUpdate {
	t.Helper()
	deadline := time.After(4 * time.Second)
	for {
		select {
		case ev := <-updates:
			if ev.text != "" || ev.status != "running" {
				return ev
			}
		case <-deadline:
			t.Fatal("等待回复超时")
		}
	}
}

func sendSSE(w http.ResponseWriter, data string) {
	fmt.Fprintf(w, "data: %s\n\n", data)
	w.(http.Flusher).Flush()
}

func TestOmniStreamBeforeResponseEnds(t *testing.T) {
	for _, status := range []string{"completed", "cancelled", "failed"} {
		t.Run(status, func(t *testing.T) {
			hold := make(chan struct{})
			release := sync.OnceFunc(func() { close(hold) })
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, in string) {
				if !strings.Contains(in, `"stream":true`) {
					t.Error("助手未请求流式输出")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				sendSSE(w, `{"choices":[{"delta":{"reasoning_content":"内部推理","content":"第一段"}}]}`)
				sendSSE(w, `{"choices":[{"delta":{"content":"，第二段"}}]}`)
				<-hold
				if status == "failed" {
					return
				}
				sendSSE(w, `{"choices":[{"delta":{"content":"。"},"finish_reason":"stop"}]}`)
				sendSSE(w, "[DONE]")
			})
			defer release()
			events := f.streamEvents()
			out := f.send(f.request())
			first := nextReply(t, events)
			if first.status != "running" || first.text != "第一段" || first.fragment != 1 {
				t.Fatal(first)
			}
			second := nextReply(t, events)
			if second.status != "running" || second.text != "第一段，第二段" || second.step != first.step || second.fragment <= first.fragment {
				t.Fatal(second)
			}
			var content, memory string
			if err := f.sess.DB.QueryRow(`SELECT t.content,r.memory FROM agent_turns t JOIN omni_runs r ON r.id=t.id WHERE t.id=?`, out.AssistantTurn.ID).Scan(&content, &memory); err != nil || content != "" || memory != "" {
				t.Fatal("部分回复进入历史", err, content, memory)
			}
			live, err := f.svc.GetSessionTurns(out.Session.ID)
			if err != nil || len(live) != 2 || live[1].Content != second.text || live[1].Status != "running" ||
				live[1].Progress.Omni.Seq != second.step || live[1].Progress.Omni.StreamSeq != second.fragment {
				t.Fatal("刷新时丢失正在接收的正文", err, live)
			}
			if status == "cancelled" {
				if err := f.svc.CancelTurn(out.AssistantTurn.ID); err != nil {
					t.Fatal(err)
				}
			}
			release()
			turn := f.wait(out, status)
			final := nextReply(t, events)
			if final.status == "running" && status == "completed" {
				if final.step != second.step || final.fragment <= second.fragment || final.text != "第一段，第二段。" {
					t.Fatal(final)
				}
				final = nextReply(t, events)
			}
			if final.step <= first.step || final.status != status || final.text != turn.Content || final.fragment != 0 || turn.Progress.Omni.StreamSeq != 0 {
				t.Fatal(final, turn)
			}
			if status == "completed" {
				if turn.Content != "第一段，第二段。" {
					t.Fatal(turn)
				}
			} else if status == "failed" && !strings.Contains(turn.Content, "回复中断") {
				t.Fatal("断流提示未说明原因", turn.Content)
			} else if strings.Contains(turn.Content, "第一段") || strings.Contains(turn.Content, "第二段") {
				t.Fatal(turn)
			}
			turns, err := f.svc.GetSessionTurns(out.Session.ID)
			if err != nil || len(turns) != 2 || turns[1].Content != final.text || turns[1].Progress.Omni.StreamSeq != 0 {
				t.Fatal(err, turns)
			}
		})
	}
}

func TestOmniStreamToolRound(t *testing.T) {
	for _, complete := range []bool{true, false} {
		t.Run(fmt.Sprint(complete), func(t *testing.T) {
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, in string) {
				if n == 1 {
					sendSSE(w, `{"choices":[{"delta":{"content":"准备核对"}}]}`)
					sendSSE(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"type":"function","id":"read","function":{"name":"read_selected_mail","arguments":"{\"ref\":"}}]}}]}`)
					sendSSE(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"M1\",\"offset\":0}"}}]},"finish_reason":"tool_calls"}]}`)
					if complete {
						sendSSE(w, "[DONE]")
					}
					return
				}
				if !strings.Contains(in, "北京时间") {
					t.Error("缺少工具结果")
				}
				sendSSE(w, `{"choices":[{"delta":{"content":"已核对 [M1]"}}]}`)
				sendSSE(w, "[DONE]")
			})
			events := f.streamEvents()
			out := f.send(f.request("one"))
			if complete {
				first := nextReply(t, events)
				if first.text != "已核对 [M1]" || first.status != "running" {
					t.Fatal(first)
				}
				turn := f.wait(out, "completed")
				if turn.Content != first.text || turn.Progress.Omni.Tools != 1 {
					t.Fatal(turn)
				}
			} else {
				turn := f.wait(out, "failed")
				if nextReply(t, events).status != "failed" || turn.Progress.Omni.Tools != 0 || f.calls.Load() != 1 {
					t.Fatal(turn)
				}
			}
		})
	}
}
