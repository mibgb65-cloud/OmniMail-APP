package services

import (
	"context"
	"strings"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
)

func TestOmniPerCallConfirmationAndSkip(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, in string) string {
		if n == 1 {
			return toolReply(readFirst, freeTime, toolRequest{"request_input", `{"question":"要使用哪个时区？"}`})
		}
		if strings.Contains(in, "15:30:00") || !strings.Contains(in, "用户跳过") || !strings.Contains(in, "按北京时间") {
			t.Error("incorrect tool results")
		}
		return textReply("需要先核对忙闲。")
	})
	out := f.send(f.request("one"))
	turn := f.wait(out, "waiting_permission")
	if f.calls.Load() != 0 || turn.Progress.Omni.Waiting.Kind != "model" {
		t.Fatal("first request without permission")
	}
	f.decide(turn, "allow", "")
	turn = f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "find_free_slots" {
		t.Fatal(turn.Progress.Omni.Waiting)
	}
	f.decide(turn, "deny", "")
	turn = f.wait(out, "waiting_input")
	if err := f.svc.ResolveRunDecision(context.Background(), turn.ID, turn.Progress.Omni.Seq, "allow", ""); err == nil {
		t.Fatal("missing answer")
	}
	f.decide(turn, "answer", "按北京时间")
	turn = f.wait(out, "waiting_permission")
	if f.calls.Load() != 1 || turn.Progress.Omni.Waiting.Kind != "model" {
		t.Fatal("second request without permission")
	}
	f.decide(turn, "allow", "")
	result := f.wait(out, "completed")
	if len(result.ToolTraces) != 3 || result.ToolTraces[1].Status != "denied" || f.calls.Load() != 2 {
		t.Fatal(result)
	}
	var decisions int
	if err := f.sess.DB.QueryRow(`SELECT count(*) FROM omni_steps WHERE run_id=? AND call_id LIKE 'decision.%'`, turn.ID).Scan(&decisions); err != nil || decisions != 4 {
		t.Fatal(decisions, err)
	}
}

func TestOmniSourceBoundaries(t *testing.T) {
	f := newOmniFixture(t, true, func(int, string) string { t.Error("unexpected outbound request"); return "" })
	req := f.request("one")
	req.WorkspaceContext.ProfileID = "different"
	if _, err := f.svc.SendTurn(context.Background(), req); err == nil {
		t.Fatal("cross profile")
	}
	req = f.request("one")
	req.WorkspaceContext.References[0].AccountID = "different"
	if _, err := f.svc.SendTurn(context.Background(), req); err == nil {
		t.Fatal("cross account")
	}
	out := f.send(f.request("one"))
	pending := f.wait(out, "waiting_permission")
	if _, err := f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='one'`); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResolveRunDecision(context.Background(), pending.ID, pending.Progress.Omni.Seq, "allow", ""); err == nil {
		t.Fatal("stale grant")
	}
	f.wait(out, "cancelled")
	out = f.send(f.request("two"))
	f.wait(out, "waiting_permission")
	disabled := false
	if _, err := f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{OmniMemory: &disabled}); err != nil {
		t.Fatal(err)
	}
	f.wait(out, "cancelled")
	out = f.send(f.request("two"))
	pending = f.wait(out, "waiting_permission")
	if _, err := f.sess.DB.Exec(`UPDATE omni_runs SET checkpoint=json_set(checkpoint,'$.Progress.waiting.expiresAt',0) WHERE id=?`, pending.ID); err != nil {
		t.Fatal(err)
	}
	f.svc.omni(f.sess).Expire(context.Background())
	f.wait(out, "cancelled")
}

func TestOmniResumeInitialCheckpoint(t *testing.T) {
	f := newOmniFixture(t, false, func(int, string) string { return textReply("恢复成功") })
	rt := f.svc.omni(f.sess)
	submitted, err := rt.Begin(context.Background(), omniagent.Request{Prompt: "继续", Session: agentharness.AgentSessionDTO{Title: "测试"}})
	if err != nil {
		t.Fatal(err)
	}
	omniagent.Recover(f.sess.DB)
	out := SendAgentTurnResponse{Session: submitted.Session, AssistantTurn: submitted.Assistant}
	turn := f.wait(out, "interrupted")
	f.decide(turn, "resume", "")
	if final := f.wait(out, "completed"); final.Content != "恢复成功" || f.calls.Load() != 1 {
		t.Fatal(final)
	}
}

func TestOmniInvalidToolsAndBudget(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(toolRequest{"send_mail", `{"ref":"M1"}`}, toolRequest{"read_selected_mail", `{"ref":"M99","offset":0}`}, toolRequest{"read_selected_mail", `{"ref":"M1","offset":-1}`})
		}
		return toolReply(readFirst)
	})
	result := f.wait(f.send(f.request("one")), "completed")
	if !result.Progress.Omni.Partial || f.calls.Load() != 4 || f.count("drafts") != 0 || f.count("outbox_jobs") != 0 {
		t.Fatal(result)
	}
	for _, trace := range result.ToolTraces[:3] {
		if trace.Status != "invalid" {
			t.Fatal(trace)
		}
	}
}
