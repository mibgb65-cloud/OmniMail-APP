package services

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
)

func TestOmniLateCorrectionAndMemoryReset(t *testing.T) {
	var plans atomic.Int32
	f := newOmniFixture(t, false, func(_ int, in string) string {
		if strings.Contains(in, "previousSummary") {
			if strings.Contains(in, `"stream":true`) {
				t.Error("记忆整理不能向聊天窗口输出流式文本")
			}
			plans.Add(1)
			if !strings.Contains(in, "周三改成下午") || !strings.Contains(in, "When should we meet?") {
				t.Error("missing candidates")
			}
			return textReply(`{"summary":"周三下午碰面。","matches":[1,500],"notes":[{"turn":1,"kind":"decision","quote":"约周三上午"},{"turn":2,"kind":"decision","quote":"周三改成下午","replaces":1},{"turn":3,"kind":"constraint","quote":"没有说过"}]}`)
		}
		if strings.Contains(in, "When should we meet?") && (!strings.Contains(in, "周三改成下午") || strings.Contains(in, "没有说过") || strings.Contains(in, "约周三上午")) {
			t.Error("memory lost or invented")
		}
		if strings.Contains(in, "新的问题") && strings.Contains(in, "周三") {
			t.Error("old memory reused")
		}
		return textReply("记下了")
	})
	rt := f.svc.omni(f.sess)
	req := f.request()
	var input omniagent.Request
	for i := 1; i <= 18; i++ {
		input.Prompt = fmt.Sprintf("日常提问 %d", i)
		if i == 1 {
			input.Prompt = "约周三上午"
		}
		if i == 2 {
			input.Prompt = "周三改成下午"
		}
		sub, err := rt.Begin(t.Context(), input)
		if err != nil {
			t.Fatal(err)
		}
		input.Session = sub.Session
		if _, err = f.sess.DB.Exec(`UPDATE omni_runs SET status='completed' WHERE id=?`, sub.Run.ID); err != nil {
			t.Fatal(err)
		}
		if _, err = f.sess.DB.Exec(`UPDATE agent_turns SET status='completed',content='收到' WHERE id=?`, sub.Run.ID); err != nil {
			t.Fatal(err)
		}
	}
	req.SessionID, req.Prompt = input.Session.ID, "When should we meet?"
	result := f.wait(f.send(req), "completed")
	p := result.Progress.Omni
	if plans.Load() != 1 || p.MemoryCount != 18 || p.Calls != 2 || len(p.Recall) != 2 || len(p.Notes) != 1 || !strings.Contains(p.Notes[0], "周三改成下午") {
		t.Fatalf("%+v", p)
	}
	for _, enabled := range []bool{false, true} {
		if _, err := f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{OmniMemory: &enabled}); err != nil {
			t.Fatal(err)
		}
	}
	req.Prompt = "新的问题"
	if next := f.wait(f.send(req), "completed"); next.Progress.Omni.MemoryCount != 0 {
		t.Fatal("revoked history was reused")
	}
}

func TestOmniConversationMemoryAcrossScopes(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		switch n {
		case 1:
			return toolReply(readFirst)
		case 2:
			return textReply("第一轮答复 [M1]。")
		case 3:
			if !strings.Contains(in, "第一问") || !strings.Contains(in, "第一轮答复 [M1]。") || strings.Contains(in, "改到北京时间15:00") {
				t.Error("切换选择或确认模式后丢失会话记忆")
			}
			return textReply("收到。")
		}
		t.Error("多余请求")
		return textReply("收到。")
	})
	req := f.request("one")
	req.Prompt, req.ApprovalMode = "第一问", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	req = f.request("two")
	req.SessionID, req.Prompt, req.ApprovalMode = first.Session.ID, "第二问", "manual"
	second := f.wait(f.send(req), "completed")
	if second.Progress.Omni.MemoryCount != 1 || second.Content != "收到。" {
		t.Fatal("会话记忆未跨选择与确认模式延续", second.Progress.Omni)
	}
}

func TestOmniTemporaryRunExcludedFromMemory(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc"}`})
		case 2:
			return textReply("临时检索答复 [S1]。")
		case 3:
			if strings.Contains(in, "临时检索答复") {
				t.Error("临时授权结果进入会话记忆")
			}
			return textReply("收到。")
		}
		t.Error("多余请求")
		return textReply("收到。")
	})
	req := f.request()
	req.Prompt, req.ApprovalMode = "搜索邮件", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	req = f.request("two")
	req.SessionID, req.Prompt, req.ApprovalMode = first.Session.ID, "新问题", "manual"
	second := f.wait(f.send(req), "completed")
	if second.Progress.Omni.MemoryCount != 0 || second.Content != "收到。" {
		t.Fatal("临时授权结果未排除在会话记忆之外", second.Progress.Omni)
	}
}

func TestOmniAutomationSuspendsAndResumes(t *testing.T) {
	f := newOmniFixture(t, true, func(_ int, in string) string { return textReply("任务完成") })
	task, err := f.svc.SaveAutomation("personal", automation.Task{Engine: "omni", Enabled: true, Name: "检查", Prompt: "测试", Cadence: "daily", LocalTime: "06:10"})
	if err != nil {
		t.Fatal(err)
	}
	if err = f.svc.RunAutomationNow("personal", task.ID, task.Revision); err != nil {
		t.Fatal(err)
	}
	run := awaitRun(t, f.svc, "waiting_permission")
	if f.calls.Load() != 0 {
		t.Fatal("background permission skipped")
	}
	turns, err := f.svc.GetSessionTurns(run.SessionID)
	if err != nil || len(turns) != 2 || turns[1].Progress.Omni.Waiting.Kind != "model" {
		t.Fatal(turns, err)
	}
	if err = f.svc.ResolveRunDecision(context.Background(), turns[1].ID, turns[1].Progress.Omni.Seq, "allow", ""); err != nil {
		t.Fatal(err)
	}
	complete := awaitRun(t, f.svc, "completed")
	if run.TurnID != complete.TurnID || f.calls.Load() != 1 {
		t.Fatal(complete)
	}
}
