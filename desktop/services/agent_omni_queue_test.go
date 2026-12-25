package services

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/automation"
)

func TestOmniIncomingQueueAndPermission(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, in string) string {
		if strings.Contains(in, "search_messages") || strings.Contains(in, "get_thread") || strings.Contains(in, "find_free_slots") || strings.Contains(in, "automation_preview") || strings.Contains(in, "calendar_preview") {
			t.Error("后台目录出现未授权的工具")
		}
		if n == 1 {
			return toolReply(readFirst)
		}
		if n != 2 || !strings.Contains(in, "14:00") || strings.Contains(in, "15:00") {
			t.Error("首轮授权包含后续来信")
		}
		return textReply("第一封已读 [M1]")
	})
	task, err := f.svc.SaveAutomation("personal", automation.Task{Engine: "omni", Name: "查看新来信", Enabled: true, Cadence: "mail", AccountID: "a", Sender: "alice@example.test", Prompt: "查看本次来信"})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := f.sess.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, id := range []string{"one", "two"} {
		added, e := automation.EnqueueMail(tx, "a", id, "", "alice@example.test", "", time.Now().UnixMilli())
		if e != nil || !added {
			t.Fatal(added, e)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	f.svc.wakeAutomations(f.sess.DB)
	var first automation.Run
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		runs, err := automation.History(t.Context(), f.sess.DB)
		if err != nil {
			t.Fatal(err)
		}
		if len(runs) == 2 && runs[1].Status == "waiting_permission" && runs[0].Status == "queued" {
			first = runs[1]
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if first.SessionID == "" || f.calls.Load() != 0 {
		t.Fatal("首次授权前没有正确挂起", first)
	}
	if _, err = f.svc.SaveAutomation("personal", task); err == nil {
		t.Fatal("等待中任务被修改")
	}
	if err = f.svc.DeleteAutomation("personal", task.ID, task.Revision); err == nil {
		t.Fatal("等待中任务被删除")
	}
	if other, err := automation.Claim(t.Context(), f.sess.DB, ""); other != nil || err != nil {
		t.Fatal("同一任务被提前领取", other, err)
	}
	a := SendAgentTurnResponse{}
	a.AssistantTurn.ID = first.TurnID
	a.Session.ID = first.SessionID
	turn := f.wait(a, "waiting_permission")
	f.decide(turn, "allow", "")
	turn = f.wait(a, "waiting_permission")
	if f.calls.Load() != 1 || !turn.Progress.Omni.Sources[0].Read {
		t.Fatal(turn)
	}
	f.decide(turn, "allow", "")
	f.wait(a, "completed")
	next := awaitRun(t, f.svc, "waiting_permission")
	if next.ID == first.ID || next.SessionID == first.SessionID || f.calls.Load() != 2 {
		t.Fatal("后续来信沿用了旧确认", next)
	}
	if err = f.svc.CancelTurn(next.TurnID); err != nil {
		t.Fatal(err)
	}
	awaitRun(t, f.svc, "cancelled")
}

func TestOmniProposalRollback(t *testing.T) {
	when := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"automation_preview", `{"start":"` + when + `","title":"提醒","body":"核对"}`})
		}
		return textReply("待确认")
	})
	turn := f.wait(f.send(f.request()), "completed")
	_, err := f.sess.DB.Exec(`CREATE TEMP TRIGGER fail_mapping BEFORE INSERT ON omni_proposals BEGIN SELECT RAISE(ABORT,'simulated'); END`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.OmniProposalAction(t.Context(), f.sess.Meta.ID, turn.ID, "P1", true)
	if err == nil || f.count("agent_automations") != 0 || f.count("omni_proposals") != 0 {
		t.Fatal("提案未完整回滚", err)
	}
}
