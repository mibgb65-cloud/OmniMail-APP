package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/mcpserver"
)

var workspaceMail = toolRequest{"get_message", `{"mailId":"one"}`}

func checkOmniFields(t *testing.T, input string) {
	t.Helper()
	for _, forbidden := range []string{"HiddenSubject", "HiddenName", "alice@example.test", "RawPrivateHeader"} {
		if strings.Contains(input, forbidden) {
			t.Errorf("共享字段中出现 %q", forbidden)
		}
	}
}

func TestOmniWorkspaceMailProjection(t *testing.T) {
	for _, call := range []toolRequest{workspaceMail, {"read_thread", `{"id":"thread"}`}, {"search_mailbox", `{"accountId":"a"}`}} {
		t.Run(call.name, func(t *testing.T) {
			f := newOmniFixture(t, true, func(n int, input string) string {
				checkOmniFields(t, input)
				if n == 1 {
					return toolReply(call)
				}
				if !strings.Contains(input, "S1 · mail id=one accountId=a") || !strings.Contains(input, "北京时间") || strings.Contains(input, "已隐藏内容") {
					t.Error("未按共享范围提供邮件")
				}
				return textReply("已核对 [S1]。")
			})
			if _, err := f.sess.DB.Exec(`UPDATE messages SET raw_headers='X-Test: RawPrivateHeader'; UPDATE messages SET body_text='已隐藏内容',ai_blocked=1 WHERE id='two'`); err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.ApprovalMode = "auto"
			p := f.wait(f.send(req), "completed").Progress.Omni
			if p.Partial || len(p.Trace) != 1 || p.Trace[0].Status != "allowed" || len(p.Sources) != 1 || !p.Sources[0].Read || p.Sources[0].ID != "one" {
				t.Fatal(p)
			}
			f.checkCount("SELECT COUNT(*) FROM omni_runs WHERE memory<>''", 0)
		})
	}
}

func TestOmniWorkspaceReadResume(t *testing.T) {
	for _, action := range []string{"resume", "expired", "revoked"} {
		t.Run(action, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				checkOmniFields(t, input)
				if n == 1 {
					return toolReply(toolRequest{"get_message", `{"mailId":"one","offset":0,"limit":1200,"format":"text"}`}, toolRequest{"request_input", `{"question":"按哪天核对？"}`})
				}
				if strings.Contains(input, "北京时间") != (action == "resume") || strings.Contains(input, "上次读取的内容已变化或过期") != (action == "expired") {
					t.Error("读取结果未按当前授权恢复")
				}
				return textReply("已核对。")
			})
			out := f.send(f.request())
			pending := f.wait(out, "waiting_permission")
			if pending.Progress.Omni.Waiting.Kind != "get_message" {
				t.Fatal(pending)
			}
			detail := pending.Progress.Omni.Waiting.Detail
			for _, item := range []string{"《HiddenSubject》", "team@example.test", "起始位置：0", "读取上限：1200", "格式：纯文本"} {
				if !strings.Contains(detail, item) {
					t.Fatalf("确认卡缺少 %s：%s", item, detail)
				}
			}
			const audit = "SELECT COUNT(*) FROM mcp_audit_logs WHERE tool_name='get_message'"
			f.checkCount(audit, 0)
			f.decide(pending, "allow", "")
			turn := f.wait(out, "waiting_input")
			f.checkCount(audit, 1)
			f.checkCount("SELECT COUNT(*) FROM omni_runs WHERE checkpoint LIKE '%北京时间%'", 0)
			switch action {
			case "expired":
				f.svc.omniReads.Clear()
			case "revoked":
				if _, err := f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='one'`); err != nil {
					t.Fatal(err)
				}
				if err := f.svc.ResolveRunDecision(t.Context(), turn.ID, turn.Progress.Omni.Seq, "answer", "周三"); err == nil {
					t.Fatal("撤权后仍可继续")
				}
				f.wait(out, "cancelled")
				if f.calls.Load() != 1 {
					t.Fatal("撤权后把内容提供给了模型")
				}
				return
			}
			f.decide(turn, "answer", "周三")
			done := f.wait(out, "completed").Progress.Omni
			if len(done.Sources) != 1 || done.Sources[0].Read != (action == "resume") {
				t.Fatal("上次读取的证据状态失效", done.Sources)
			}
			f.checkCount(audit, 1)
		})
	}
}

func TestOmniWorkspaceViewSnapshot(t *testing.T) {
	for _, id := range []string{"one", ""} {
		t.Run("selected-"+id, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				if n == 1 {
					return toolReply(toolRequest{"get_workspace_context", "{}"})
				}
				checkOmniFields(t, input)
				if strings.Contains(input, "other-folder") || !strings.Contains(input, "pinned-folder") {
					t.Error("使用了提交后切换的视图")
				}
				return textReply("已核对。")
			})
			req := f.request()
			req.WorkspaceContext.SelectedMailID = id
			req.WorkspaceContext.ActiveFolder = "pinned-folder"
			out := f.send(req)
			turn := f.wait(out, "waiting_permission")
			f.svc.mcpMgr.SyncWorkspaceContext(f.sess.Meta.ID, mcpserver.WorkspaceContextDTO{ProfileID: f.sess.Meta.ID, Screen: "mail", SelectedMailID: "two", ActiveFolder: "other-folder"})
			f.decide(turn, "allow", "")
			f.wait(out, "completed")
		})
	}
}

func TestOmniWorkspaceSelectedConversation(t *testing.T) {
	for _, tc := range []struct{ mode, kind, id string }{
		{"manual", "peer", "alice@example.test"},
		{"auto", "conversation", "email:alice@example.test"},
		{"manual", "conversation", "contact:person"},
		{"auto", "peer", "group:thread"},
	} {
		t.Run(tc.mode+"-"+tc.kind, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				checkOmniFields(t, input)
				if n == 1 {
					return toolReply(toolRequest{"get_workspace_context", "{}"})
				}
				if n == 2 {
					var req struct{ Messages []struct{ Content string } }
					var view struct{ References []struct{ PeerKey string } }
					if json.Unmarshal([]byte(input), &req) != nil || len(req.Messages) == 0 || json.Unmarshal([]byte(req.Messages[len(req.Messages)-1].Content), &view) != nil || len(view.References) != 1 || view.References[0].PeerKey == "" {
						t.Error("缺少任务提交时的对话")
						return textReply("停止")
					}
					return toolReply(toolRequest{"get_conversation", fmt.Sprintf(`{"peerKey":%q}`, view.References[0].PeerKey)})
				}
				if !strings.Contains(input, "北京时间") {
					t.Error("未读到所选对话内容")
				}
				return textReply("已核对。")
			})
			if tc.id == "contact:person" {
				if _, err := f.sess.DB.Exec(`INSERT INTO contacts(id,name,email,updated_at) VALUES('person','联系人','alice@example.test',1)`); err != nil {
					t.Fatal(err)
				}
			}
			req := f.request()
			req.ApprovalMode = tc.mode
			req.WorkspaceContext.Screen = "chat"
			req.WorkspaceContext.References = []mcpserver.WorkspaceReference{{Kind: tc.kind, ID: tc.id}}
			if tc.kind == "peer" {
				req.WorkspaceContext.SelectedPeerEmail = tc.id
			}
			out := f.send(req)
			if tc.mode == "manual" {
				for _, name := range []string{"get_workspace_context", "get_conversation"} {
					pending := f.wait(out, "waiting_permission")
					if pending.Progress.Omni.Waiting.Kind != name {
						t.Fatal(pending.Progress.Omni.Waiting.Kind)
					}
					f.svc.mcpMgr.SyncWorkspaceContext(f.sess.Meta.ID, mcpserver.WorkspaceContextDTO{ProfileID: f.sess.Meta.ID, Screen: "mail", SelectedMailID: "two"})
					f.decide(pending, "allow", "")
				}
			}
			p := f.wait(out, "completed").Progress.Omni
			if len(p.Sources) != 2 || p.Tools != 2 || p.Partial {
				t.Fatal(p.Trace)
			}
		})
	}
}
