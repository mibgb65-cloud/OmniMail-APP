package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

func TestChatRejectsReplayedRequestAndRevokedSharing(t *testing.T) {
	sess, s := setupMailActions(t)
	s.AiIncludeSenderName = true
	s.AiBaseURL = memoryServer(t, func(_ []ChatMessage) string {
		changed := s
		changed.AiIncludeSenderName = false
		saveActionSettings(t, sess, changed)
		return "回答已经生成"
	})
	saveActionSettings(t, sess, s)
	bus := events.NewBus()
	gw := NewGateway(bus)
	result := make(chan string, 1)
	bus.Subscribe(func(name string, _ any) {
		if name == events.AiDone || name == events.AiError {
			result <- name
		}
	})
	req := AskMailRequest{MailID: "mail-a", Question: "谁发的？", ConsentConfirmed: true}
	if _, err := gw.AskMailStream(sess, req); err != nil {
		t.Fatal(err)
	}
	select {
	case event := <-result:
		if event != events.AiError {
			t.Fatal("收紧共享后仍提交了本轮回答")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("没有收到范围变化通知")
	}
	if _, turns, err := gw.GetCachedInsight(t.Context(), sess.DB, "mail-a"); err != nil || len(turns) != 0 {
		t.Fatal("共享变化后仍然落库")
	}
	req.RequestID = "aireq-00000000-0000-4000-8000-000000000099"
	for i := 0; i <= 11; i++ {
		id := fmt.Sprint(i)
		if i == 0 {
			id = req.RequestID
		}
		if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "test", id, "问题", "回复", sharingScope(s)); err != nil {
			t.Fatal(err)
		}
		if i == 0 || i == 11 {
			if _, err := gw.AskMailStream(sess, req); apperr.CodeOf(err) != apperr.CodeInvalidInput {
				t.Fatal("首页或归档里的同一请求被重复接受")
			}
		}
	}
	req.Question = string([]byte{0xff})
	if _, err := normalizeMailAskRequest(req); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("接受了无效字符")
	}
}

func TestChatContextPreservesEvidenceWithinBudget(t *testing.T) {
	m := ChatMemory{Summary: strings.Repeat("报", 900), Through: 80}
	for range 4 {
		m.Recent = append(m.Recent, AiChatTurn{Role: "user", Content: strings.Repeat("问", 1000)}, AiChatTurn{Role: "assistant", Content: strings.Repeat("答", 1000)})
	}
	for i := 1; i <= maxChatNotes; i++ {
		m.Notes = append(m.Notes, ChatMemoryNote{Turn: i, Kind: "constraint", Quote: strings.Repeat("要", 125) + fmt.Sprint(i)})
		m.Highlights = append(m.Highlights, strings.Repeat("旧", 290))
	}
	for i := 1; i <= recallPairs; i++ {
		m.Related = append(m.Related, AiChatTurn{Content: strings.Repeat("问", 380)}, AiChatTurn{Content: strings.Repeat("答", 610) + fmt.Sprintf("来源%d", i)})
	}
	background := m.background()
	if utf8.RuneCountInString(background)+recentChars > historyChars || !strings.Contains(background, "来源3") || !strings.Contains(background, "要8") {
		t.Fatal("历史预算超限或丢失已选择的原文和用户要求")
	}
	const last = "这是最新的要求"
	messages := buildAskMessages("邮件", m, last, true, "zh-CN", "")
	if !strings.HasSuffix(messages[len(messages)-1].Content, last) {
		t.Fatal("缺少当前问题")
	}
}

func TestChatClearAfterCancelWaitsForWriter(t *testing.T) {
	sess, settings := setupMailActions(t)
	gw := NewGateway(nil)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	release, err := gw.beginChatOperation(ctx, sess, "mail-a")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	cancel()
	// 一个已取消、尚未完成回滚的写入必须继续占有操作锁。清空调用本身也可以取消。
	waiting, stop := context.WithTimeout(t.Context(), 15*time.Millisecond)
	defer stop()
	if err := gw.ClearMailChat(waiting, sess, "mail-a"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("清空未等待取消的写入退出: %v", err)
	}
	finished := make(chan error, 1)
	go func() { finished <- gw.ClearMailChat(t.Context(), sess, "mail-a") }()
	if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "model", "old", "提问", "回答", sharingScope(settings)); err != nil {
		t.Fatal(err)
	}
	release()
	select {
	case err = <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("清空未在写入退出后继续")
	}
	if _, turns, err := gw.GetCachedInsight(t.Context(), sess.DB, "mail-a"); err != nil || len(turns) != 0 {
		t.Fatal("清空后仍有旧回答")
	}
}
