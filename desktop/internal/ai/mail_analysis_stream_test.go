package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"omnimail/internal/events"
)

func TestAnalysisStreamIsIndependentOfChat(t *testing.T) {
	sess, settings := setupMailActions(t)
	if err := appendChatTurnsToDB(sess.Ctx, sess.DB, "mail-a", "model", "prior", "历史问题", "历史回答", mailSharingScope{Subject: false, History: true}); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []ChatMessage }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 || req.Messages[1].Content != "提取待办" {
			t.Error("快捷分析混入历史问答或缺少指令")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"待办清单\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	settings.AiBaseURL = server.URL
	saveActionSettings(t, sess, settings)
	bus := events.NewBus()
	result := make(chan string, 1)
	bus.Subscribe(func(name string, payload any) {
		switch name {
		case events.AiDone:
			result <- payload.(events.AiDonePayload).FullText
		case events.AiError:
			result <- payload.(events.AiErrorPayload).Message
		}
	})
	gw := NewGateway(bus)
	_, err := gw.AskMailStream(sess, AskMailRequest{
		MailID: "mail-a", Question: "提取待办", AnalysisOnly: true, ConsentConfirmed: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case answer := <-result:
		if answer != "待办清单" {
			t.Fatalf("分析结果异常：%s", answer)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("等待分析结果超时")
	}
	_, turns, err := gw.GetCachedInsight(sess.Ctx, sess.DB, "mail-a")
	if err != nil || len(turns) != 2 || turns[1].Content != "历史回答" {
		t.Fatal("正文分析更改了问答历史")
	}
}
