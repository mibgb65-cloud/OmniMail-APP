package ai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
)

func TestSemanticFallbackAndConsent(t *testing.T) {
	sess, s := setupMailActions(t)
	var requests, replies atomic.Int32
	s.AiRequireConfirmEachTime = true
	s.AiBaseURL = memoryServer(t, func(messages []ChatMessage) string {
		payload := messages[len(messages)-1].Content
		if strings.Contains(messages[0].Content, "previousSummary") {
			switch requests.Add(1) {
			case 1:
				return "invalid"
			case 2:
				return `{"summary":"\u0000","matches":[-2,0,981]}`
			case 3:
				changed := config.LoadProfileSettings(sess.ProfileDir)
				changed.AiIncludeChatHistory = false
				if err := config.SaveProfileSettings(sess.ProfileDir, changed); err != nil {
					t.Error(err)
				}
				return `{"summary":"已撤销共享","matches":[1]}`
			default:
				t.Error("关闭历史共享仍在请求整理")
			}
		}
		n := replies.Add(1)
		if strings.Contains(payload, "橙色包装") != (n <= 2) || strings.Contains(payload, "自动总结") {
			t.Error("异常回退或历史隔离错误")
		}
		return "完成"
	})
	saveActionSettings(t, sess, s)
	for i := range 20 {
		if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "test", fmt.Sprint(i), "订单B601", "橙色包装", sharingScope(s)); err != nil {
			t.Fatal(err)
		}
	}
	bus := events.NewBus()
	gw := NewGateway(bus)
	done := make(chan bool, 1)
	bus.Subscribe(func(name string, payload any) {
		if name == events.AiDone || name == events.AiError {
			done <- name == events.AiDone
		}
	})
	req := AskMailRequest{MailID: "mail-a", Question: "B601"}
	if _, err := gw.AskMailStream(sess, req); apperr.CodeOf(err) != apperr.CodeAiConsentRequired || requests.Load() != 0 {
		t.Fatal("未经确认启动了整理")
	}
	req.ConsentConfirmed = true
	for i := range 5 {
		s.AiIncludeChatHistory = i != 2
		req.AnalysisOnly = i == 3
		saveActionSettings(t, sess, s)
		if _, err := gw.AskMailStream(sess, req); err != nil {
			t.Fatal(err)
		}
		select {
		case ok := <-done:
			if ok != (i != 4) {
				t.Fatal("整理异常应允许回答，撤销共享应中断下一次请求")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("等待回退超时")
		}
	}
	saveActionSettings(t, sess, s)
	m, err := PreviewChatMemory(t.Context(), sess, "mail-a", "", false)
	if err != nil || m.Summary != "" || len(m.LastRecall) != 0 || requests.Load() != 3 || replies.Load() != 4 {
		t.Fatal("无效记忆写入或请求次数错误")
	}
}

func TestCancelSemanticRecall(t *testing.T) {
	sess, s := setupMailActions(t)
	started := make(chan struct{}, 1)
	canceled := make(chan struct{}, 1)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		started <- struct{}{}
		select {
		case <-r.Context().Done():
			canceled <- struct{}{}
		case <-time.After(3 * time.Second):
			t.Error("未中断记忆请求")
		}
	}))
	defer server.Close()
	s.AiBaseURL = server.URL
	saveActionSettings(t, sess, s)
	for i := range 14 {
		if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "test", fmt.Sprint(i), "提问", "回答", sharingScope(s)); err != nil {
			t.Fatal(err)
		}
	}
	gw := NewGateway(nil)
	id, err := gw.AskMailStream(sess, AskMailRequest{MailID: "mail-a", Question: "查询历史", ConsentConfirmed: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("未发起记忆请求")
	}
	gw.CancelRequest(id)
	select {
	case <-canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("取消超时")
	}
	wait, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	for {
		release, err := gw.beginChatOperation(t.Context(), sess, "mail-a")
		if err == nil {
			release()
			break
		}
		select {
		case <-wait.Done():
			t.Fatal("取消后未释放本封邮件")
		case <-time.After(time.Millisecond):
		}
	}
	m, err := PreviewChatMemory(t.Context(), sess, "mail-a", "", false)
	if err != nil || m.Total != 14 || m.Summary != "" || requests.Load() != 1 {
		t.Fatal("取消后继续请求或写入了数据")
	}
}

func TestSemanticCatalogBudgetAndExpansion(t *testing.T) {
	m := ChatMemory{Through: 900, topics: map[int]string{}, Total: 1012}
	for n := 1; n <= 1000; n++ {
		m.catalog = append(m.catalog, strings.Repeat("装箱", 75))
		if n <= 900 {
			m.topics[n] = "包装规格"
		}
	}
	input, allowed, through := m.semanticInput(strings.Repeat("长期追问", 2000))
	if through != 924 || len(allowed) >= 1000 || utf8.RuneCountInString(input) > 22000 || !strings.Contains(input, "包装规格") {
		t.Fatal("大规模历史预算或主题索引不正确")
	}
	for n := 20; n < 500; n++ {
		if !allowed[n] {
			sess, settings := setupMailActions(t)
			scope := sharingScope(settings)
			for i := 1; i <= m.Total; i++ {
				answer := "装箱"
				if i == n {
					answer = "尾款核销模具费"
				}
				if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "model", fmt.Sprint(i), "普通问题", answer, scope); err != nil {
					t.Fatal(err)
				}
			}
			var trace chatTrace
			m.resolveSources(t.Context(), sess.DB, AskMailRequest{MailID: "mail-a"}, scope, true, nil, []string{"模具费", "核销"}, &trace)
			if len(trace.Matches) != 1 || trace.Matches[0] != n || len(m.Related) != 2 || m.Related[1].Content != "尾款核销模具费" {
				t.Fatal("语义扩展未覆盖候选集外的历史")
			}
			return
		}
	}
	t.Fatal("缺少未直接进入上下文的轮次")
}
