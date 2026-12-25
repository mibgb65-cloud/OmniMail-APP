package services

import (
	"strings"
	"sync"
	"testing"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
	"omnimail/internal/omniagent"
)

func (f *omniFixture) clear(id string) {
	f.t.Helper()
	service := NewAiService(f.svc.mgr, ai.NewGateway(f.svc.bus))
	AttachAgentMemory(service, f.svc)
	if err := service.ClearMailChat(f.t.Context(), id); err != nil {
		f.t.Fatal(err)
	}
}

func TestOmniForgetWaitingAndRunning(t *testing.T) {
	t.Run("waiting", func(t *testing.T) {
		f := newOmniFixture(t, true, func(int, string) string { t.Error("清空后继续调用模型"); return "" })
		req := f.request("one")
		req.IncludeChat = true
		out := f.send(req)
		waiting := f.wait(out, "waiting_permission")
		separate := f.send(f.request("one"))
		f.wait(separate, "waiting_permission")
		f.clear("two")
		f.wait(out, "waiting_permission")
		f.clear("one")
		f.wait(out, "cancelled")
		if err := f.svc.ResolveRunDecision(t.Context(), waiting.ID, waiting.Progress.Omni.Seq, "allow", ""); err == nil {
			t.Fatal("旧授权仍生效")
		}
		other := f.wait(separate, "waiting_permission")
		if err := f.svc.CancelTurn(other.ID); err != nil {
			t.Fatal(err)
		}
		f.wait(separate, "cancelled")
	})
	t.Run("in-flight", func(t *testing.T) {
		started, release := make(chan struct{}), make(chan struct{})
		finish := sync.OnceFunc(func() { close(release) })
		f := newOmniFixture(t, false, func(n int, _ string) string {
			if n == 1 {
				return toolReply(readFirst)
			}
			if n == 2 {
				close(started)
			}
			<-release
			return textReply("过期信息")
		})
		defer finish()
		req := f.request("one")
		req.IncludeChat = true
		out := f.send(req)
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("没有读到邮件")
		}
		f.clear("one")
		finish()
		turn := f.wait(out, "cancelled")
		if strings.Contains(turn.Content, "过期信息") || f.calls.Load() != 2 {
			t.Fatal(turn.Content)
		}
		r, err := omniagent.Load(f.sess.DB, turn.ID)
		if err != nil || r.History || r.Progress.Waiting != nil || len(r.Rounds) > 0 {
			t.Fatal("清空后仍有可恢复记录", err)
		}
	})
}

func TestOmniApprovalRevocation(t *testing.T) {
	for _, change := range []string{"reject", "delete", "forget", "source", "settings"} {
		t.Run(change, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, _ string) string {
				if n == 1 {
					return toolReply(readFirst, previewFirst)
				}
				return textReply("请核对。")
			})
			req := f.request("one")
			req.IncludeChat = change == "forget"
			out := f.send(req)
			turn := f.wait(out, "completed")
			f.act(turn, "save")
			approval := f.act(turn, "send").ApprovalID
			var err error
			switch change {
			case "reject":
				err = f.svc.mcpMgr.RejectSendRequest(f.sess, approval)
			case "delete":
				err = f.svc.DeleteSession(out.Session.ID)
			case "forget":
				f.clear("one")
			case "source":
				_, err = f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='one'`)
			case "settings":
				off := false
				_, err = f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{AiIncludeChatHistory: &off})
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.svc.mcpMgr.ApproveSendRequest(f.sess, approval); err == nil || f.count("outbox_jobs") != 0 {
				t.Fatal("撤销后仍然入队")
			}
			result, err := mcpserver.GetApprovalByID(f.sess.DB, approval)
			if err != nil || result.State != mcpserver.ApprovalRejected {
				t.Fatalf("审批状态 %s %v", result.State, err)
			}
		})
	}
}
