package services

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/mcpserver"
)

func TestOmniNavigateSearchResult(t *testing.T) {
	for _, state := range []string{"opened", "cancelled", "deleted", "offline"} {
		t.Run(state, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, _ string) string {
				switch n {
				case 1:
					return toolReply(toolRequest{"search_mailbox", `{"view":"subjects","order":"asc","pageSize":1}`})
				case 2:
					return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S1","folder":"starred","searchQuery":"irrelevant"}`})
				}
				return textReply("已跳转到指定邮件。")
			})
			setSubjectSharing(t, f)
			delivered := make(chan events.AgentUINavigatePayload, 2)
			if state != "offline" {
				bus := events.NewBus()
				f.svc.mcpMgr = mcpserver.NewManager(f.svc.mgr, nil, bus)
				t.Cleanup(f.svc.mcpMgr.Close)
				bus.Subscribe(func(name string, payload any) {
					if name == events.AgentUINavigate {
						delivered <- payload.(events.AgentUINavigatePayload)
					}
				})
			}
			req := f.request("two")
			req.Prompt, req.ApprovalMode = "查找最早的邮件并打开", "auto"
			run := f.send(req)
			if state != "offline" {
				select {
				case nav := <-delivered:
					if nav.RequestID == "" || nav.ExpiresAt <= time.Now().UnixMilli() || nav.ProfileID != f.sess.Meta.ID ||
						nav.MailID != "one" || nav.AccountID != "a" || nav.Folder != "inbox" || nav.SearchQuery != "" {
						t.Fatalf("未定位到正确的原信 %+v", nav)
					}
					target := events.OpenMailIntent{ProfileID: nav.ProfileID, AccountID: nav.AccountID, MailID: nav.MailID}
					if state == "deleted" {
						if _, err := f.sess.DB.Exec("DELETE FROM messages WHERE id=?", nav.MailID); err != nil {
							t.Fatal(err)
						}
					}
					detail, err := NewMailService(f.svc.mgr, nil, nil).GetNotificationMail(target)
					loaded := err == nil && detail.ID == target.MailID && detail.AccountID == target.AccountID
					if loaded != (state != "deleted") {
						t.Fatal("读取原信结果异常", err)
					}
					opened := loaded && state != "cancelled"
					wrong := target
					wrong.MailID = "two"
					f.svc.ConfirmMailNavigation(nav.RequestID, wrong, !opened)
					f.svc.ConfirmMailNavigation("old-request", target, !opened)
					f.svc.ConfirmMailNavigation(nav.RequestID, target, opened)
					f.svc.ConfirmMailNavigation(nav.RequestID, target, !opened)
				case <-time.After(4 * time.Second):
					t.Fatal("未收到邮件定位事件")
				}
			}
			status := "completed"
			if state == "deleted" {
				// 已检索的原信消失后，资料复核会终止后续模型请求。
				status = "failed"
			}
			turn := f.wait(run, status)
			p := turn.Progress.Omni
			if len(p.Trace) != 2 || len(delivered) != 0 {
				t.Fatalf("跳转次数异常 %+v", p.Trace)
			}
			if state == "opened" {
				if p.Partial || p.Trace[1].Summary != "已打开指定邮件" {
					t.Fatal(p.Trace)
				}
			} else if !p.Partial || p.Trace[1].Status != "error" || !strings.Contains(turn.Content, "未能确认跳转") || strings.Contains(turn.Content, "已跳转") {
				t.Fatalf("未打开时错误报告成功 %s %+v", turn.Content, p.Trace)
			}
		})
	}
}
