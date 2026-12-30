package services

import (
	"strings"
	"testing"

	"omnimail/internal/events"
	"omnimail/internal/mcpserver"
	"omnimail/internal/omniagent"
)

// 同一会话先搜另一个人，再列出一组同主题的邮件，随后点名核对其中一封。
func TestOmniFollowupMailJump(t *testing.T) {
	modes := []string{"plain", "manual", "no-citation", "remapped", "override", "ambiguous", "stale", "revoked", "new-topic", "conflict", "legacy", "free"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				return jumpModelReply(t, mode, n, input)
			})
			setSubjectSharing(t, f)
			if _, err := f.sess.DB.Exec(`UPDATE messages SET subject='同主题';
 INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at)
 VALUES ('other','a','thread','inbox','other','other@example.test','另一话题','旧话题',3,3)`); err != nil {
				t.Fatal(err)
			}
			bus := events.NewBus()
			f.svc.mcpMgr = mcpserver.NewManager(f.svc.mgr, nil, bus)
			t.Cleanup(f.svc.mcpMgr.Close)
			nav := make(chan events.AgentUINavigatePayload, 4)
			bus.Subscribe(func(name string, payload any) {
				if name == events.AgentUINavigate {
					msg := payload.(events.AgentUINavigatePayload)
					nav <- msg
					f.svc.ConfirmMailNavigation(msg.RequestID, events.OpenMailIntent{ProfileID: msg.ProfileID, AccountID: msg.AccountID, MailID: msg.MailID}, true)
				}
			})
			req := f.request()
			req.ApprovalMode, req.Prompt = "auto", "查旧联系人"
			first := f.send(req)
			f.wait(first, "completed")
			req.SessionID, req.Prompt = first.Session.ID, "同主题"
			f.wait(f.send(req), "completed")
			if mode != "ambiguous" {
				req.Prompt = "[S3] 第二封"
				checked := f.wait(f.send(req), "completed")
				if mode == "plain" {
					// 老版本只保存了上一组候选。下轮仍须从用户指定和实际读取恢复单封焦点。
					if _, err := f.sess.DB.Exec(`UPDATE omni_runs SET checkpoint=json_set(checkpoint,'$.Followup.Focus',json('["S2","S3"]'),'$.Followup.GoalID',?) WHERE id=?`, first.AssistantTurn.ID, checked.ID); err != nil {
						t.Fatal(err)
					}
				}
			}
			req.Prompt = "跳转"
			want := "two"
			switch mode {
			case "manual":
				req.ApprovalMode = "manual"
			case "remapped":
				req.WorkspaceContext.SelectedMailID = "one"
				req.Prompt = "请打开上面那封邮件"
			case "override":
				req.Prompt = "跳转到【s2】"
				want = "one"
			case "stale":
				req.Prompt = "打开 [S88]"
			case "revoked":
				if _, err := f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='two'`); err != nil {
					t.Fatal(err)
				}
			case "new-topic":
				req.Prompt = "打开设置"
			case "free":
				req.Prompt = "能让我看一眼刚才咱们聊的那份原件吗"
			}
			out := f.send(req)
			if mode == "manual" {
				p := f.wait(out, "waiting_permission")
				if p.Progress.Omni.Waiting.Kind != "ui_navigate" || len(nav) > 0 {
					t.Fatal("未确认 ui_navigate")
				}
				f.decide(p, "allow", "")
			}
			if mode == "ambiguous" || mode == "conflict" || mode == "legacy" || mode == "free" {
				pending := f.wait(out, "waiting_input")
				if !strings.Contains(pending.Progress.Omni.Waiting.Detail, "S3") || len(nav) != 0 {
					t.Fatal("候选不明确时应先询问")
				}
				answer := "S3"
				if mode == "free" {
					answer = "改成另一封，第一封"
					want = "one"
				}
				f.decide(pending, "answer", answer)
			}
			if mode == "stale" {
				pending := f.wait(out, "waiting_input")
				if len(nav) != 0 || !strings.Contains(pending.Progress.Omni.Waiting.Detail, "核对") || f.calls.Load() != 6 {
					t.Fatal("目标失效时应在本地询问")
				}
				if err := f.svc.CancelTurn(pending.ID); err != nil {
					t.Fatal(err)
				}
				return
			}
			if mode == "revoked" {
				turn := f.wait(out, "completed")
				if len(nav) != 0 || !strings.Contains(turn.Content, "不可用") {
					t.Fatal("撤权后不应继续跳转", turn.Content)
				}
				return
			}
			turn := f.wait(out, "completed")
			if mode == "new-topic" {
				if len(nav) != 0 || !strings.Contains(turn.Content, "独立要求") {
					t.Fatal(turn.Content)
				}
				return
			}
			for _, trace := range turn.Progress.Omni.Trace {
				if trace.ToolName == "search_mailbox" || trace.ToolName == "get_message" {
					t.Fatal("未复用上文的定位结果")
				}
			}
			select {
			case msg := <-nav:
				if msg.MailID != want || msg.SearchQuery != "" || len(nav) != 0 || !strings.Contains(turn.Content, "已打开") {
					t.Fatal("错误跳转", msg, turn.Content)
				}
			default:
				t.Fatal("未跳转", turn.Content)
			}
			saved, err := omniagent.Load(f.sess.DB, turn.ID)
			wantRef := "S3"
			if mode == "remapped" || mode == "override" || mode == "free" {
				wantRef = "S2"
			}
			if err != nil || saved.MemoryScope == "" || saved.OpenedRef != wantRef || saved.Followup == nil || len(saved.Followup.Focus) != 1 || saved.Followup.Focus[0] != wantRef {
				t.Fatal("未保存唯一的焦点或会话记忆范围", saved)
			}
			if mode != "free" && (saved.Followup.Single == nil || !*saved.Followup.Single) {
				t.Fatal("单封目标未保存为单封焦点")
			}
		})
	}
}
