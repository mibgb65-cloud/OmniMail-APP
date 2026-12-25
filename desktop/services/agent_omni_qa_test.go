package services

import (
	"strings"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/events"
	"omnimail/internal/mcpserver"
	"omnimail/internal/omniagent"
)

func TestOmniAttachmentPinnedBeforeConsent(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "original"
		if replace {
			name = "replaced"
		}
		t.Run(name, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, in string) string {
				if n == 1 {
					return toolReply(readFirst)
				}
				if replace || !strings.Contains(in, "original content") || strings.Contains(in, "unexpected content") {
					t.Error("附件共享错误")
				}
				return textReply("[M1] 已核对")
			})
			put := func(text string) string {
				hash, _, _, err := f.sess.Blobs.PutAttachment(strings.NewReader(text))
				if err != nil {
					t.Fatal(err)
				}
				return hash
			}
			_, err := f.sess.DB.Exec(`INSERT INTO attachments(id,message_id,filename,ext,mime_type,status,size_bytes,blob_sha256) VALUES('att','one','note.txt','txt','text/plain','ready',16,?)`, put("original content"))
			if err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.WorkspaceContext.References = []mcpserver.WorkspaceReference{{Kind: "attachment", ID: "att", AccountID: "a"}}
			out := f.send(req)
			waiting := f.wait(out, "waiting_permission")
			if !replace {
				f.decide(waiting, "allow", "")
				turn := f.wait(out, "completed")
				if turn.Progress.Omni.Partial || !turn.Progress.Omni.Sources[0].Read {
					t.Fatal(turn)
				}
				return
			}
			_, err = f.sess.DB.Exec(`UPDATE attachments SET blob_sha256=? WHERE id='att'`, put("unexpected content"))
			if err != nil {
				t.Fatal(err)
			}
			if err = f.svc.ResolveRunDecision(t.Context(), waiting.ID, waiting.Progress.Omni.Seq, "allow", ""); err == nil {
				t.Fatal("替换附件后旧授权仍有效")
			}
			f.wait(out, "cancelled")
			if f.calls.Load() != 1 {
				t.Fatal("替换后的内容交给了模型")
			}
		})
	}
}

func TestOmniReapplyForSend(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(readFirst, previewFirst)
		}
		return textReply("请核对。")
	})
	turn := f.wait(f.send(f.request("one")), "completed")
	f.act(turn, "save")
	first := f.act(turn, "send")
	if _, err := f.sess.DB.Exec(`UPDATE mcp_send_approvals SET expires_at=0 WHERE id=?`, first.ApprovalID); err != nil {
		t.Fatal(err)
	}
	second := f.act(turn, "send")
	if second.ApprovalID == first.ApprovalID || second.State != mcpserver.ApprovalPending {
		t.Fatal(second)
	}
	if err := f.svc.mcpMgr.RejectSendRequest(f.sess, second.ApprovalID); err != nil {
		t.Fatal(err)
	}
	third := f.act(turn, "send")
	if third.ApprovalID == second.ApprovalID || third.State != mcpserver.ApprovalPending || f.act(turn, "send").ApprovalID != third.ApprovalID {
		t.Fatal(third)
	}
	for _, stale := range []string{first.ApprovalID, second.ApprovalID} {
		if _, err := f.svc.mcpMgr.ApproveSendRequest(f.sess, stale); err == nil || f.count("outbox_jobs") != 0 {
			t.Fatal("旧审批被复用")
		}
	}
	if _, err := f.svc.mcpMgr.ApproveSendRequest(f.sess, third.ApprovalID); err != nil || f.count("outbox_jobs") != 1 {
		t.Fatal(err)
	}
}

func TestOmniForgetSelectedMailWithoutChat(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(readFirst)
		}
		return textReply("仅本轮可见的结果")
	})
	req := f.request("one")
	req.IncludeChat = false
	f.svc.bus = events.NewBus()
	cleared := make(chan events.AgentTurnDeltaPayload, 1)
	f.svc.bus.Subscribe(func(name string, event any) {
		if name == events.AgentTurnDelta {
			delta := event.(events.AgentTurnDeltaPayload)
			if delta.ContentSnapshot == nil {
				cleared <- delta
			}
		}
	})
	out := f.send(req)
	turn := f.wait(out, "completed")
	load := func() (string, string) {
		var memory, scope string
		if e := f.sess.DB.QueryRow(`SELECT memory,scope FROM omni_runs WHERE id=?`, turn.ID).Scan(&memory, &scope); e != nil {
			t.Fatal(e)
		}
		return memory, scope
	}
	before, key := load()
	if before == "" {
		t.Fatal("未创建记忆")
	}
	f.clear("two")
	if unrelated, _ := load(); unrelated != before {
		t.Fatal("误删其他邮件记忆")
	}
	f.clear("one")
	select {
	case change := <-cleared:
		if change.TurnID != turn.ID || change.Status != "completed" {
			t.Fatal("清除记录时错误更新了其他回复")
		}
	default:
		t.Fatal("清除历史应仅更新记忆和审批状态，不能重播已完成的正文")
	}
	after, newKey := load()
	r, err := omniagent.Load(f.sess.DB, turn.ID)
	if err != nil || after != "" || key == newKey || len(r.Sources) > 0 || r.Progress.MemoryCount != 0 {
		t.Fatal("未清理派生记忆", err)
	}
	if f.wait(out, "completed").Content != turn.Content {
		t.Fatal("清理记忆误删会话正文")
	}
	req.SessionID = out.Session.ID
	if next := f.wait(f.send(req), "completed"); next.Progress.Omni.MemoryCount != 0 {
		t.Fatal("清空后仍然召回旧记忆")
	}
}

func TestAgentToolTraceByCallID(t *testing.T) {
	service := &AgentService{bus: events.NewBus(), traceBufs: map[string][]agentharness.ToolTraceItem{"turn": {}}}
	service.bus.Subscribe(service.onBusEvent)
	sink := serviceTurnSink{svc: service, turnID: "turn"}
	for _, ev := range []struct{ id, status string }{{"a", "running"}, {"b", "running"}, {"b", "allowed"}, {"b", "running"}} {
		sink.OnToolTrace(agentharness.ToolTraceItem{CallID: ev.id, ToolName: "find_free_slots", Status: ev.status})
	}
	got := service.mergeRecordedTraces("turn", nil)
	if len(got) != 2 || got[0].CallID != "a" || got[0].Status != "running" || got[1].CallID != "b" || got[1].Status != "allowed" {
		t.Fatal(got)
	}
}
