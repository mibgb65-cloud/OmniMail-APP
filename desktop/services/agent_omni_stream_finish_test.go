package services

import (
	"net/http"
	"testing"
	"time"
)

func TestOmniStreamFlushesAndWithdrawsToolText(t *testing.T) {
	f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, _ string) {
		if n == 1 {
			sendSSE(w, `{"choices":[{"delta":{"content":"暂定计划"}}]}`)
			sendSSE(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"type":"function","id":"ask","function":{"name":"request_input","arguments":"{\"question\":\"指定日期\"}"}}]},"finish_reason":"tool_calls"}]}`)
		} else {
			sendSSE(w, `{"choices":[{"delta":{"content":"首段"}}]}`)
			sendSSE(w, `{"choices":[{"delta":{"content":"末段"},"finish_reason":"stop"}]}`)
		}
		sendSSE(w, "[DONE]")
	})
	updates := f.streamEvents()
	out := f.send(f.request())
	turn := f.wait(out, "waiting_input")
	if turn.Content != "" {
		t.Fatal("临时正文已进入历史")
	}
	f.decide(turn, "answer", "明天")
	f.wait(out, "completed")
	var withdrew, flushed bool
	for {
		select {
		case event := <-updates:
			if event.status == "running" && event.fragment > 0 {
				withdrew = withdrew || event.text == "" && event.fragment > 1
				flushed = flushed || event.text == "首段末段"
			}
			if event.status == "completed" {
				if !withdrew || !flushed || event.text != "首段末段" {
					t.Fatal(withdrew, flushed, event)
				}
				return
			}
		case <-time.After(2 * time.Second):
			t.Fatal("未收到完整流事件")
		}
	}
}
