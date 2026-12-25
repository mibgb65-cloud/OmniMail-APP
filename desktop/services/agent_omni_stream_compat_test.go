package services

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"omnimail/internal/config"
)

func TestOmniStreamFallbackAsksBeforeRetry(t *testing.T) {
	f := newOmniHTTPFixture(t, true, func(w http.ResponseWriter, n int, in string) {
		if n == 1 {
			if !strings.Contains(in, `"stream":true`) {
				t.Error("首轮缺少流式请求")
			}
			http.Error(w, "Streaming is not supported", http.StatusBadRequest)
			return
		}
		if n != 2 || strings.Contains(in, `"stream":`) || !strings.Contains(in, `"tools"`) {
			t.Error("普通回复应保留原工具目录且只重发一次")
		}
		fmt.Fprint(w, textReply("完整回答"))
	})
	out := f.send(f.request())
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	second := f.wait(out, "waiting_permission")
	if f.calls.Load() != 1 || second.Progress.Omni.Waiting.Kind != "model" {
		t.Fatal("跳过确认", second)
	}
	f.decide(second, "allow", "")
	turn := f.wait(out, "completed")
	if turn.Content != "完整回答" || turn.Progress.Omni.Calls != 2 || f.calls.Load() != 2 {
		t.Fatal(turn)
	}
}

func TestOmniStreamUnrelatedErrorsAreNotRetried(t *testing.T) {
	for _, message := range []string{
		"upstream: unsupported model",
		"Unknown parameter: 'stream_options'",
		"Unsupported parameter: 'tool_choice'",
		`{"error":{"code":"unsupported_parameter","param":"temperature","message":"This parameter is not supported when streaming"}}`,
	} {
		t.Run(message, func(t *testing.T) {
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, _ int, _ string) {
				http.Error(w, message, http.StatusBadRequest)
			})
			turn := f.wait(f.send(f.request()), "failed")
			if f.calls.Load() != 1 || turn.Progress.Omni.Calls != 1 {
				t.Fatal("参数错误引发重复请求", f.calls.Load())
			}
		})
	}
}

func TestOmniStreamGuards(t *testing.T) {
	for _, text := range []string{"已发送邮件", "见 [M7]"} {
		t.Run(text, func(t *testing.T) {
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, in string) {
				sendSSE(w, fmt.Sprintf(`{"choices":[{"delta":{"content":%q}}]}`, text))
				sendSSE(w, "[DONE]")
			})
			events := f.streamEvents()
			turn := f.wait(f.send(f.request()), "completed")
			first := nextReply(t, events)
			if !turn.Progress.Omni.Partial || first.status != "completed" || first.text != turn.Content || strings.Contains(first.text, text) {
				t.Fatal(first, turn)
			}
		})
	}
}

func TestOmniStreamRevocation(t *testing.T) {
	for _, change := range []string{"forget", "disable"} {
		t.Run(change, func(t *testing.T) {
			hold := make(chan struct{})
			release := sync.OnceFunc(func() { close(hold) })
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, _ string) {
				if n == 1 {
					fmt.Fprint(w, toolReply(readFirst))
					return
				}
				sendSSE(w, `{"choices":[{"delta":{"content":"第一段"}}]}`)
				<-hold
				sendSSE(w, `{"choices":[{"delta":{"content":"迟到"},"finish_reason":"stop"}]}`)
				sendSSE(w, "[DONE]")
			})
			defer release()
			updates := f.streamEvents()
			req := f.request("one")
			req.IncludeChat = true
			out := f.send(req)
			first := nextReply(t, updates)
			if first.status != "running" || first.text != "第一段" {
				t.Fatal(first)
			}
			if change == "forget" {
				f.clear("one")
			} else {
				off := false
				if _, err := f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{OmniMemory: &off}); err != nil {
					t.Fatal(err)
				}
			}
			final := nextReply(t, updates)
			release()
			turn := f.wait(out, "cancelled")
			if final.status != "cancelled" || final.step <= first.step || final.text != turn.Content || strings.Contains(turn.Content, "第一段") || strings.Contains(turn.Content, "迟到") {
				t.Fatal(final, turn)
			}
		})
	}
}

// 移动邮件、更新安全检查结果等不会触发设置通知。在下一段到达时也要复核权限。
func TestOmniStreamRechecksSharing(t *testing.T) {
	for _, change := range []string{"blocked", "trash", "danger", "settings", "unrelated"} {
		t.Run(change, func(t *testing.T) {
			hold, finish := make(chan struct{}), make(chan struct{})
			release := sync.OnceFunc(func() { close(hold) })
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, _ string) {
				if n == 1 {
					fmt.Fprint(w, toolReply(readFirst))
					return
				}
				sendSSE(w, `{"choices":[{"delta":{"content":"第一段"}}]}`)
				<-hold
				sendSSE(w, `{"choices":[{"delta":{"content":"，第二段"}}]}`)
				<-finish
				sendSSE(w, "[DONE]")
			})
			defer release()
			defer close(finish)
			updates := f.streamEvents()
			out := f.send(f.request("one"))
			if first := nextReply(t, updates); first.text != "第一段" || first.status != "running" {
				t.Fatal(first)
			}
			var err error
			switch change {
			case "blocked":
				_, err = f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='one'`)
			case "trash":
				_, err = f.sess.DB.Exec(`UPDATE messages SET folder='trash' WHERE id='one'`)
			case "danger":
				_, err = f.sess.DB.Exec(`UPDATE messages SET security_json='{"level":"danger"}' WHERE id='one'`)
			case "settings":
				s := config.LoadProfileSettings(f.sess.ProfileDir)
				s.AiIncludeRecipientNames = !s.AiIncludeRecipientNames
				err = config.SaveProfileSettings(f.sess.ProfileDir, s)
			case "unrelated":
				_, err = f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='two'`)
			}
			if err != nil {
				t.Fatal(err)
			}
			live, err := f.svc.GetSessionTurns(out.Session.ID)
			if err != nil || len(live) != 2 {
				t.Fatal(err, live)
			}
			release()
			next := nextReply(t, updates)
			if change == "unrelated" {
				if next.text != "第一段，第二段" || live[1].Content != "第一段" {
					t.Fatal(next, live)
				}
				if err := f.svc.CancelTurn(out.AssistantTurn.ID); err != nil {
					t.Fatal(err)
				}
				return
			}
			if next.status != "failed" || strings.Contains(next.text, "第一段") || live[1].Content != "" {
				t.Fatal("撤权后仍显示流式内容", next, live[1].Content)
			}
			turn := f.wait(out, "failed")
			if turn.Content != next.text || f.calls.Load() != 2 {
				t.Fatal("请求被重放或保存了中间结果", turn)
			}
		})
	}
}
