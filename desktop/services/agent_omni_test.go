package services

import (
	"context"
	"strings"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/mcpserver"
	"omnimail/internal/omniagent"
	"omnimail/internal/outbox"
)

func TestOmniScheduleAndApprove(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, data string) string {
		for _, hidden := range []string{"HiddenName", "HiddenMeeting", "HiddenSubject", "@example.test"} {
			if strings.Contains(data, hidden) {
				t.Errorf("shared %s", hidden)
			}
		}
		switch n {
		case 1:
			if !strings.Contains(data, "先说结论") {
				t.Error("missing preference")
			}
			return toolReply(readFirst, toolRequest{"read_selected_mail", `{"ref":"M2","offset":0}`}, freeTime)
		case 2:
			for _, want := range []string{"改到北京时间15:00", "15:30:00", "16:30:00", `\"conflict\":true`} {
				if !strings.Contains(data, want) {
					t.Errorf("missing %s", want)
				}
			}
			return toolReply(previewFirst)
		default:
			return textReply("[M2] 15:00 有安排。已生成回复预览。")
		}
	})
	req := f.request("one", "two")
	req.SubmissionID = "test-schedule"
	out := f.send(req)
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "find_free_slots" || len(turn.ToolTraces) != 2 {
		t.Fatalf("unexpected checkpoint %+v", turn)
	}
	var raw string
	if err := f.sess.DB.QueryRow(`SELECT checkpoint FROM omni_runs WHERE id=?`, turn.ID).Scan(&raw); err != nil || strings.Contains(raw, "改到北京时间") {
		t.Fatal("邮件原文重复写入检查点", err)
	}
	if again := f.send(req); again.AssistantTurn.ID != turn.ID {
		t.Fatal("duplicate submission")
	}
	other := req
	other.SessionID, other.SubmissionID = out.Session.ID, "next"
	if _, err := f.svc.SendTurn(context.Background(), other); err == nil {
		t.Fatal("second task while waiting")
	}
	omniagent.Recover(f.sess.DB)
	f.decide(turn, "allow", "")
	result := f.wait(out, "completed")
	if err := f.svc.ResolveRunDecision(context.Background(), turn.ID, turn.Progress.Omni.Seq, "allow", ""); err == nil {
		t.Fatal("replayed decision")
	}
	p := result.Progress.Omni
	if p.Calls != 3 || p.Tools != 4 || len(p.Replies) != 1 || len(result.ToolTraces) != 4 {
		t.Fatalf("unexpected result %+v", p)
	}
	if f.count("drafts") != 0 {
		t.Fatal("wrote without user confirmation")
	}
	saved := f.act(turn, "save")
	if saved.DraftID == "" || saved.State != "saved" || f.act(turn, "save").DraftID != saved.DraftID {
		t.Fatal(saved)
	}
	apr := f.act(turn, "send")
	if apr.ApprovalID == "" || apr.State != mcpserver.ApprovalPending || f.count("outbox_jobs") != 0 {
		t.Fatal(apr)
	}
	if f.act(turn, "send").ApprovalID != apr.ApprovalID {
		t.Fatal("duplicate approval")
	}
	approval, err := mcpserver.GetApprovalByID(f.sess.DB, apr.ApprovalID)
	if err != nil || approval.FromEmail != "team@example.test" || len(approval.To) != 1 || approval.To[0] != "HiddenName <alice@example.test>" || approval.BodyPreview != "确认的内容" {
		t.Fatalf("approval %+v %v", approval, err)
	}
	done := make(chan error, 2)
	for range 2 {
		go func() { _, e := f.svc.mcpMgr.ApproveSendRequest(f.sess, apr.ApprovalID); done <- e }()
	}
	e1, e2 := <-done, <-done
	if e1 != nil && e2 != nil || f.count("outbox_jobs") != 1 {
		t.Fatalf("approval failed %v %v", e1, e2)
	}
	if after := f.act(turn, "status"); after.State == mcpserver.ApprovalPending || after.State == "saved" {
		t.Fatal(after)
	}
	if undone := f.act(turn, "undo"); undone.State != "canceled" {
		t.Fatal(undone)
	}
}

func (f *omniFixture) count(table string) int {
	f.t.Helper()
	var n int
	if err := f.sess.DB.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func (f *omniFixture) act(turn agentharness.AgentTurnDTO, action string) agentharness.OmniReply {
	f.t.Helper()
	v, err := f.svc.OmniReplyAction(context.Background(), f.sess.Meta.ID, turn.ID, "M1", action, "确认的内容")
	if err != nil {
		f.t.Fatal(action, err)
	}
	return v
}

func TestOmniApprovalRejectsChangedDraft(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(readFirst, previewFirst)
		}
		return textReply("请核对。")
	})
	turn := f.wait(f.send(f.request("one")), "completed")
	draft := f.act(turn, "save")
	apr := f.act(turn, "send")
	d, err := outbox.GetDraft(f.sess.DB, draft.DraftID)
	if err != nil {
		t.Fatal(err)
	}
	d.Body = "changed"
	d.To = []string{"other@example.test"}
	if _, err = outbox.SaveDraft(f.sess.DB, d); err != nil {
		t.Fatal(err)
	}
	if _, err = f.svc.mcpMgr.ApproveSendRequest(f.sess, apr.ApprovalID); err == nil || f.count("outbox_jobs") != 0 {
		t.Fatal("changed draft was enqueued")
	}
}
