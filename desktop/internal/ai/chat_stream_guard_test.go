package ai

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"omnimail/internal/events"
)

func TestChatStreamingRevokeStopsOutput(t *testing.T) {
	for _, mode := range []string{"settings-hook", "next-chunk", "analysis"} {
		t.Run(mode, func(t *testing.T) {
			sess, s := setupMailActions(t)
			wait := make(chan struct{})
			release := sync.OnceFunc(func() { close(wait) })
			cancelled := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", "text/event-stream")
				write := func(text string) {
					fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", text)
					w.(http.Flusher).Flush()
				}
				write("第一段")
				select {
				case <-wait:
					write("撤权后的内容")
				case <-r.Context().Done():
					close(cancelled)
					return
				}
				select {
				case <-r.Context().Done():
					close(cancelled)
				case <-time.After(3 * time.Second):
				}
			}))
			defer server.Close()
			defer release()
			s.AiBaseURL = server.URL
			s.AiIncludeSenderName = true
			saveActionSettings(t, sess, s)
			bus := events.NewBus()
			gw := NewGateway(bus)
			seen := make(chan string, 8)
			bus.Subscribe(func(name string, payload any) {
				switch name {
				case events.AiChunk:
					seen <- payload.(events.AiChunkPayload).Delta
				case events.AiError, events.AiDone:
					seen <- name
				}
			})
			req := AskMailRequest{MailID: "mail-a", Question: "请总结", ConsentConfirmed: true, AnalysisOnly: mode == "analysis"}
			id, err := gw.AskMailStream(sess, req)
			if err != nil {
				t.Fatal(err)
			}
			defer gw.CancelRequest(id)
			expect := func(want string) {
				t.Helper()
				select {
				case got := <-seen:
					if got != want {
						t.Fatal(want, got)
					}
				case <-time.After(4 * time.Second):
					t.Fatal("等待超时", want)
				}
			}
			expect("第一段")
			s.AiIncludeSenderName = false
			saveActionSettings(t, sess, s)
			if mode == "settings-hook" {
				gw.OnSettingsChanged(sess, s)
			} else {
				release()
			}
			expect(events.AiError)
			select {
			case <-cancelled:
			case <-time.After(4 * time.Second):
				t.Fatal("模型请求仍未中止")
			}
			release()
			if _, turns, e := gw.GetCachedInsight(t.Context(), sess.DB, "mail-a"); e != nil || len(turns) != 0 {
				t.Fatal(e, turns)
			}
			if len(seen) > 0 {
				t.Fatal("撤权后仍推送", <-seen)
			}
		})
	}
}
