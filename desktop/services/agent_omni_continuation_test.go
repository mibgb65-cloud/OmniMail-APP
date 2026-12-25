package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// 部分兼容服务要求在工具回填时带回同一轮的 reasoning_content。
// 用同一服务的两次请求验证续接，临时字段不能出现在界面、历史或恢复检查点中。
func TestOmniStreamToolContinuation(t *testing.T) {
	for _, mode := range []string{"stream", "json", "resume"} {
		t.Run(mode, func(t *testing.T) {
			hold := make(chan struct{})
			release := sync.OnceFunc(func() { close(hold) })
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, in string) {
				if n == 1 {
					if mode == "json" {
						body := strings.Replace(toolReply(readFirst), `"message":{`, `"message":{"reasoning_content":"仅协议续接",`, 1)
						fmt.Fprint(w, body)
						return
					}
					sendSSE(w, `{"choices":[{"delta":{"reasoning_content":"仅协议"}}]}`)
					if mode == "resume" {
						sendSSE(w, `{"choices":[{"delta":{"reasoning_content":"续接","tool_calls":[{"index":0,"id":"qa","function":{"name":"request_input","arguments":"{\"question\":\"如何安排？\"}"}}]},"finish_reason":"tool_calls"}]}`)
					} else {
						sendSSE(w, `{"choices":[{"delta":{"reasoning_content":"续接","tool_calls":[{"index":0,"id":"read","function":{"name":"read_selected_mail","arguments":"{\"ref\":\"M1\",\"offset\":0}"}}]},"finish_reason":"tool_calls"}]}`)
					}
					sendSSE(w, "[DONE]")
					return
				}
				if n != 2 {
					t.Error("多余请求")
				}
				var req struct {
					Messages []struct {
						Role, Content string
						Reasoning     string `json:"reasoning_content"`
					}
				}
				if err := json.Unmarshal([]byte(in), &req); err != nil {
					t.Error(err)
				}
				if mode == "resume" {
					if len(req.Messages) != 2 || strings.Contains(in, "仅协议") || !strings.Contains(in, "明天上午") {
						t.Error("挂起后没有用已确认的依据继续")
					}
				} else if len(req.Messages) != 4 || req.Messages[2].Role != "assistant" || req.Messages[2].Reasoning != "仅协议续接" || req.Messages[2].Content != "" || req.Messages[3].Role != "tool" || !strings.Contains(req.Messages[3].Content, "北京时间") {
					t.Error("工具调用缺少服务要求的续接信息")
				}
				sendSSE(w, `{"choices":[{"delta":{"reasoning_content":"最后一段内部字段","content":"核对完成"}}]}`)
				<-hold
				sendSSE(w, "[DONE]")
			})
			defer release()
			events := f.streamEvents()
			out := f.send(f.request("one"))
			check := func() {
				t.Helper()
				var raw string
				if err := f.sess.DB.QueryRow(`SELECT r.checkpoint||r.memory||t.content||t.reasoning_text||t.progress_json||t.tool_traces_json FROM omni_runs r JOIN agent_turns t ON t.id=r.id WHERE r.id=?`, out.AssistantTurn.ID).Scan(&raw); err != nil || strings.Contains(raw, "仅协议") || strings.Contains(raw, "内部字段") {
					t.Fatal("协议临时信息进入持久化内容", err)
				}
			}
			if mode == "resume" {
				turn := f.wait(out, "waiting_input")
				check()
				if ev := nextReply(t, events); ev.status != "waiting_input" || ev.text != "" {
					t.Fatal(ev)
				}
				f.decide(turn, "answer", "明天上午")
			}
			if ev := nextReply(t, events); ev.status != "running" || ev.text != "核对完成" {
				t.Fatal(ev)
			}
			if out.AssistantTurn.Progress.Omni.Sources[0].Read {
				t.Fatal("工具执行改写了尚未交付的初始快照")
			}
			check()
			release()
			if turn := f.wait(out, "completed"); turn.Content != "核对完成" || turn.ReasoningText != "" || turn.Progress.Omni.Tools != 1 {
				t.Fatal(turn)
			}
			check()
		})
	}
}
