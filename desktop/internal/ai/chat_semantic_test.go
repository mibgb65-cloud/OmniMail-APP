package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/storage"
)

func memoryServer(t *testing.T, respond func([]ChatMessage) string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ Messages []ChatMessage }
		if json.NewDecoder(r.Body).Decode(&payload) != nil || len(payload.Messages) < 2 {
			t.Error("无效的模型请求")
			http.Error(w, "bad request", 400)
			return
		}
		answer := respond(payload.Messages)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", answer)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestSemanticRecallAndIncrementalSummary(t *testing.T) {
	sess, s := setupMailActions(t)
	s.AiPersonalMemory = "简洁些"
	scope := sharingScope(s)
	const ask = "Can the prototype cost be credited against a bulk purchase?"
	const summary = "已更正，批量采购可冲抵。"
	const answer = "可以按约定抵扣。"
	const detail = "试制费用可从大货款中扣减"
	add := func(id int, q, a string, sc mailSharingScope) {
		t.Helper()
		if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "test", fmt.Sprint(id), q, a, sc); err != nil {
			t.Fatal(err)
		}
	}
	add(0, "样品费怎么处理？", "单独结算", scope)
	add(1, "更正规则", strings.Repeat("行", 1200)+detail, scope)
	private := scope
	private.Sender = !scope.Sender
	add(50, "不共享的历史", "跨范围信息", private)
	for i := 2; i < 30; i++ {
		add(i, fmt.Sprintf("确认包装%d", i), "包装完好，通知 test@example.org", scope)
	}
	var planners, answers atomic.Int32
	s.AiBaseURL = memoryServer(t, func(messages []ChatMessage) string {
		content := messages[len(messages)-1].Content
		if strings.Contains(content, "跨范围信息") || strings.Contains(content, "@") {
			t.Error("共享范围或脱敏错误")
		}
		if strings.Contains(messages[0].Content, "previousSummary") {
			var input struct {
				Question, PreviousSummary string
				Update                    []string
			}
			if err := json.Unmarshal([]byte(content), &input); err != nil || strings.Contains(content, s.AiPersonalMemory) {
				t.Error("整理输入异常")
			}
			switch planners.Add(1) {
			case 1:
				if len(input.Update) != 18 || input.Question != ask || !strings.Contains(content, detail) {
					t.Error("未提供无共同关键词的原文或长答案末尾")
				}
				return `{"summary":"已更正，批量采购可冲抵。","matches":[900,2,2,-1,1]}`
			case 2:
				if len(input.Update) != 0 || input.PreviousSummary != summary {
					t.Error("没有复用上次总结")
				}
				return `{"summary":"不应覆盖","matches":[2]}`
			case 3:
				if len(input.Update) != 6 || input.PreviousSummary != summary || !strings.HasPrefix(input.Update[0], "#19 ") {
					t.Error("没有增量更新总结")
				}
				return `{"summary":"包装完好，费用可冲抵。","topics":["一","二","三","四","五","六"],"matches":[2]}`
			}
		}
		if answers.Add(1) <= 2 && (!strings.Contains(content, summary) || !strings.Contains(content, detail) || strings.Contains(content, "不应覆盖")) {
			t.Error("未将已选原文与正确总结交给回答模型")
		}
		return answer
	})
	saveActionSettings(t, sess, s)
	bus := events.NewBus()
	gw := NewGateway(bus)
	done := make(chan string, 1)
	bus.Subscribe(func(name string, payload any) {
		switch name {
		case events.AiDone:
			done <- payload.(events.AiDonePayload).FullText
		case events.AiError:
			done <- "error"
		case events.AiChunk:
			if payload.(events.AiChunkPayload).Delta != answer {
				t.Error("整理结果流入聊天区")
			}
		}
	})
	send := func() {
		t.Helper()
		if _, err := gw.AskMailStream(sess, AskMailRequest{MailID: "mail-a", Question: ask, ConsentConfirmed: true}); err != nil {
			t.Fatal(err)
		}
		select {
		case result := <-done:
			if result != answer {
				t.Fatal("未得到最终回答")
			}
		case <-time.After(4 * time.Second):
			t.Fatal("问答超时")
		}
	}
	preview := func() ChatMemory {
		t.Helper()
		m, err := PreviewChatMemory(t.Context(), sess, "mail-a", ask, false)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	if m := preview(); len(m.Related) > 0 || planners.Load() > 0 || strings.Contains(strings.Join(m.Highlights, ""), detail) {
		t.Fatal("测试应排除本地关键词、要点和预览外发")
	}
	send()
	if err := storage.CheckpointAndClose(sess.DB); err != nil {
		t.Fatal(err)
	}
	db, err := storage.OpenProfileDB(sess.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	sess.DB = db
	if m := preview(); m.Summary != summary || m.Through != 18 || len(m.LastRecall) != 4 || m.LastRecall[0].ID != "0-user" || !strings.Contains(m.LastRecall[3].Content, detail) {
		t.Fatal("重启后总结或语义来源丢失，或未剔除无效编号")
	}
	send()
	for i := 32; i < 36; i++ {
		add(i, "包装", "完好", scope)
	}
	send()
	if m := preview(); m.Through != 24 || m.topics[19] != "一" || planners.Load() != 3 || answers.Load() != 3 {
		t.Fatal("增量索引或请求次数不正确")
	}
	s.AiPersonalMemory = "修改后的偏好"
	saveActionSettings(t, sess, s)
	if m := preview(); m.Summary != "" || len(m.LastRecall) > 0 || len(m.topics) > 0 {
		t.Fatal("不同偏好复用了总结")
	}
	s.AiPersonalMemory = "简洁些"
	saveActionSettings(t, sess, s)
	if err := gw.ClearMailChat(t.Context(), sess, "mail-a"); err != nil {
		t.Fatal(err)
	}
	if m := preview(); m.Total != 0 || m.Summary != "" || len(m.LastRecall) > 0 || len(m.topics) > 0 {
		t.Fatal("清空后仍有记忆")
	}
}
