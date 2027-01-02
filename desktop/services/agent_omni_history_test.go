package services

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"omnimail/internal/agentharness"
)

func TestOmniHistoryPages(t *testing.T) {
	hold := make(chan struct{})
	release := sync.OnceFunc(func() { close(hold) })
	f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, _ int, _ string) {
		sendSSE(w, `{"choices":[{"delta":{"content":"第一段"}}]}`)
		<-hold
		sendSSE(w, `{"choices":[{"delta":{"content":"，已完成"},"finish_reason":"stop"}]}`)
		sendSSE(w, "[DONE]")
	})
	defer release()
	s, err := f.svc.CreateSession("omni")
	if err != nil {
		t.Fatal(err)
	}
	// 固定所有旧消息的毫秒时间，以实际写入顺序核对分页边界。
	tx, err := f.sess.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i := 0; i < 122; i++ {
		role := "user"
		if i%2 != 0 {
			role = "assistant"
		}
		_, err := tx.Exec(`INSERT INTO agent_turns(id,session_id,role,content,status,created_at) VALUES(?,?,?,?,'completed',1100)`, fmt.Sprint(i), s.ID, role, fmt.Sprint(i))
		if err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	events := f.streamEvents()
	req := f.request()
	req.SessionID = s.ID
	req.SubmissionID = "same-request"
	out := f.send(req)
	if out.Session.Title != "0" {
		t.Fatal("预建会话应以第一条用户消息命名")
	}
	first := nextReply(t, events)
	page, err := f.svc.GetOmniHistory(s.ID, "")
	if err != nil || len(page) != 40 || !page[0].HasEarlier || page[0].Role != "user" {
		t.Fatal(err, len(page))
	}
	now := page[len(page)-1]
	if first.status != "running" || now.Content != "第一段" || now.Progress.Omni.StreamSeq != first.fragment {
		t.Fatal(now)
	}
	again := f.send(req)
	if again.UserTurn.ID != out.UserTurn.ID || again.AssistantTurn.ID != now.ID || again.AssistantTurn.Content != now.Content || again.AssistantTurn.Progress.Omni.StreamSeq != first.fragment || f.calls.Load() != 1 {
		t.Fatal("重复提交应恢复当前进度", again.AssistantTurn)
	}
	release()
	if f.wait(out, "completed").Content != "第一段，已完成" {
		t.Fatal("未收到完整结果")
	}
	if final := f.send(req).AssistantTurn; final.ID != now.ID || final.Content != "第一段，已完成" || final.Status != "completed" || f.calls.Load() != 1 {
		t.Fatal("完成后重复提交不应再次执行", final)
	}
	want := 121
	for {
		for i := len(page) - 1; i >= 0; i-- {
			item := page[i]
			if item.ID == out.AssistantTurn.ID || item.ID == out.UserTurn.ID {
				continue
			}
			if item.ID != fmt.Sprint(want) || item.HasEarlier && i != 0 {
				t.Fatal(want, item.ID)
			}
			want--
		}
		if !page[0].HasEarlier {
			break
		}
		page, err = f.svc.GetOmniHistory(s.ID, page[0].ID)
		if err != nil || len(page) == 0 || len(page) > 40 {
			t.Fatal(err, len(page))
		}
	}
	all, err := f.svc.GetSessionTurns(s.ID)
	if want != -1 || err != nil || len(all) != 124 || all[0].HasEarlier {
		t.Fatal(err, want, len(all))
	}
	other, err := f.svc.CreateSession("omni")
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := agentharness.InsertTurn(f.sess.DB, agentharness.AgentTurnDTO{SessionID: other.ID, Role: "user", Content: "其他会话"})
	if err != nil {
		t.Fatal(err)
	}
	for _, cursor := range []string{foreign.ID, "missing"} {
		if result, e := f.svc.GetOmniHistory(s.ID, cursor); e == nil || len(result) != 0 {
			t.Fatal("接受了不属于该会话的分页位置", len(result))
		}
	}
	cli, err := agentharness.CreateSession(f.sess.DB, "codex", "本机", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.svc.GetOmniHistory(cli.ID, ""); err == nil {
		t.Fatal("错误的引擎")
	}
}
