package services

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

func TestOmniStreamLockAndResume(t *testing.T) {
	hold := make(chan struct{})
	release := sync.OnceFunc(func() { close(hold) })
	f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, _ string) {
		if n == 1 {
			sendSSE(w, `{"choices":[{"delta":{"content":"临时片段"}}]}`)
			<-hold
			sendSSE(w, `{"choices":[{"delta":{"content":"迟到回复"}}]}`)
		} else {
			sendSSE(w, `{"choices":[{"delta":{"content":"新的回复"},"finish_reason":"stop"}]}`)
		}
		sendSSE(w, "[DONE]")
	})
	defer release()
	pin := "123456"
	if _, err := f.svc.mgr.UpdateProfile(profilemgr.UpdateProfileRequest{ID: "personal", NewPIN: &pin}); err != nil {
		t.Fatal(err)
	}
	updates := f.streamEvents()
	out := f.send(f.request())
	first := nextReply(t, updates)
	if first.fragment == 0 || first.text != "临时片段" {
		t.Fatal(first)
	}
	if err := f.svc.mgr.LockProfile("personal"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.GetOmniHistory(out.Session.ID, ""); err == nil {
		t.Fatal("工作空间锁定后仍能查看预览")
	}
	release()
	if _, err := f.svc.mgr.SwitchProfile("personal", pin); err != nil {
		t.Fatal(err)
	}
	turn := f.wait(out, "interrupted")
	if turn.Progress.Omni.StreamSeq != 0 || turn.Progress.Omni.Seq <= first.step || strings.Contains(turn.Content, "临时片段") || f.calls.Load() != 1 {
		t.Fatal("解锁后仍在显示之前的步骤", turn)
	}
	f.decide(turn, "resume", "")
	if next := nextReply(t, updates); next.text != "新的回复" || next.step <= turn.Progress.Omni.Seq {
		t.Fatal(next)
	}
	if final := f.wait(out, "completed"); final.Content != "新的回复" || f.calls.Load() != 2 {
		t.Fatal(final)
	}
}

func TestOmniRecoveredStepRejectsOldEvents(t *testing.T) {
	f := newOmniFixture(t, false, func(int, string) string { return textReply("继续后完成") })
	rt := f.svc.omni(f.sess)
	submitted, err := rt.Begin(t.Context(), omniagent.Request{Prompt: "核对", Session: agentharness.AgentSessionDTO{Title: "测试"}})
	if err != nil {
		t.Fatal(err)
	}
	omniagent.Recover(f.sess.DB)
	omniagent.Recover(f.sess.DB)
	recovered, err := omniagent.Load(f.sess.DB, submitted.Run.ID)
	if err != nil || recovered.Seq != submitted.Run.Seq+1 || recovered.Progress.Seq != recovered.Seq {
		t.Fatal("恢复应当使上一次运行的分片失效", err)
	}
	page, err := f.svc.GetOmniHistory(submitted.Session.ID, "")
	if err != nil || len(page) != 2 || page[1].Progress.Omni.Seq != recovered.Seq || page[1].Status != "interrupted" {
		t.Fatal("历史与检查点不一致", err)
	}
	if _, err := rt.Resume(t.Context(), recovered.ID, submitted.Run.Seq, "resume", ""); err == nil {
		t.Fatal("旧的恢复操作仍然有效")
	}
}
