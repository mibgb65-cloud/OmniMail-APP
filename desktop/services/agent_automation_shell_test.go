package services

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/automation"
	"omnimail/internal/events"
)

type automationPermDriver struct {
	agentharness.Driver
	started   chan agentharness.TurnRequest
	decisions chan agentharness.PermissionDecision
	denied    chan agentharness.PermissionDecision
}

func (d *automationPermDriver) ID() string { return "codex" }

func (d *automationPermDriver) RunTurn(ctx context.Context, req agentharness.TurnRequest, sink agentharness.EventSink) (agentharness.TurnOutcome, error) {
	d.started <- req
	prompter, ok := sink.(agentharness.PermissionPrompter)
	if !ok {
		return agentharness.TurnOutcome{}, errors.New("缺少权限确认通道")
	}
	for i := 0; i < 2; i++ {
		decision := prompter.RequestToolPermission(ctx, agentharness.ToolPermissionRequest{
			ToolName: "Bash", Summary: "执行本机命令 · echo automation", RiskLevel: "elevated", PerCommand: true,
		})
		if ctx.Err() != nil {
			return agentharness.TurnOutcome{}, ctx.Err()
		}
		d.decisions <- decision
	}
	d.denied <- prompter.RequestToolPermission(ctx, agentharness.ToolPermissionRequest{
		ToolName: "Write", Summary: "写入文件", RiskLevel: "elevated",
	})
	return agentharness.TurnOutcome{Content: "后台命令完成"}, nil
}

func TestCodexAutomationCommandsConfirmOneByOne(t *testing.T) {
	svc, sess, _ := testAutomations(t)
	driver := &automationPermDriver{
		started: make(chan agentharness.TurnRequest, 1), decisions: make(chan agentharness.PermissionDecision, 2),
		denied: make(chan agentharness.PermissionDecision, 1),
	}
	svc.drivers["codex"] = driver
	bus := events.NewBus()
	svc.bus = bus
	var mu sync.Mutex
	counts := map[string]int{}
	bus.Subscribe(func(name string, payload any) {
		if name != events.AgentAutomation {
			return
		}
		data, ok := payload.(map[string]string)
		if !ok || data["profileId"] != sess.Meta.ID {
			return
		}
		mu.Lock()
		counts[data["status"]]++
		mu.Unlock()
	})
	task, err := svc.SaveAutomation("personal", automation.Task{
		Name: "后台命令", Enabled: true, Cadence: "daily", LocalTime: "09:10", Prompt: "执行本机命令",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.RunAutomationNow("personal", task.ID, task.Revision); err != nil {
		t.Fatal(err)
	}
	select {
	case req := <-driver.started:
		if !req.AdvancedPermissions {
			t.Fatal("自动化未继承默认开启的高级权限")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("未启动自动化驱动")
	}
	pending := waitPendingPermission(t, svc, 1)
	if !pending[0].PerCommand || pending[0].ToolName != "Bash" || pending[0].ProfileID != sess.Meta.ID {
		t.Fatalf("后台命令审批请求异常：%+v", pending[0])
	}
	run := awaitRun(t, svc, "waiting_permission")
	if run.TurnID != pending[0].TurnID {
		t.Fatalf("等待状态未绑定当前回合：%+v", run)
	}
	if err = svc.ResolveToolPermission(pending[0].RequestID, string(agentharness.PermissionAllowSession)); err != nil {
		t.Fatal(err)
	}
	if got := <-driver.decisions; got != agentharness.PermissionAllowOnce {
		t.Fatalf("后台命令未强制逐条授权：%v", got)
	}
	if svc.hasSessionGrant(sess.Meta.ID, run.SessionID, "Bash") {
		t.Fatal("后台命令写入了本会话授权")
	}
	second := waitPendingPermission(t, svc, 1)
	if second[0].RequestID == pending[0].RequestID {
		t.Fatal("第二条命令复用了前一次确认")
	}
	if err = svc.ResolveToolPermission(second[0].RequestID, string(agentharness.PermissionAllowOnce)); err != nil {
		t.Fatal(err)
	}
	if got := <-driver.decisions; got != agentharness.PermissionAllowOnce {
		t.Fatalf("第二条命令授权异常：%v", got)
	}
	if got := <-driver.denied; got != agentharness.PermissionDeny {
		t.Fatalf("后台非命令工具应直接拒绝：%v", got)
	}
	done := awaitRun(t, svc, "completed")
	if done.TurnID != run.TurnID {
		t.Fatalf("自动化未继续完成：%+v", done)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		ok := counts["waiting_permission"] >= 2 && counts["completed"] >= 1
		snapshot := counts
		mu.Unlock()
		if ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("自动化状态事件未通知等待与完成：%+v", snapshot)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
