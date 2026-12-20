package services

import (
	"context"
	"sync"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/events"
)

func waitPendingPermission(t *testing.T, svc *AgentService, want int) []events.AgentPermissionRequestPayload {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		pending := svc.ListPendingToolPermissions()
		if len(pending) == want {
			return pending
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待待审批工具请求超时：当前 %d 条，预期 %d 条", len(pending), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestAgentPermissionApprovalFlow(t *testing.T) {
	contacts, sess := directoryFixture(t)
	profile := sess.Meta.ID
	bus := events.NewBus()
	agent := NewAgentService(contacts.mgr, nil, bus)

	var mu sync.Mutex
	requested := []events.AgentPermissionRequestPayload{}
	resolved := []events.AgentPermissionResolvedPayload{}
	traces := []events.AgentToolTracePayload{}
	bus.Subscribe(func(name string, payload any) {
		mu.Lock()
		defer mu.Unlock()
		switch name {
		case events.AgentPermissionRequest:
			requested = append(requested, payload.(events.AgentPermissionRequestPayload))
		case events.AgentPermissionResolved:
			resolved = append(resolved, payload.(events.AgentPermissionResolvedPayload))
		case events.AgentToolTrace:
			traces = append(traces, payload.(events.AgentToolTracePayload))
		}
	})

	// 后台自动化请求外部工具必须直接拒绝，不能弹出交互审批。
	bg := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-bg", turnID: "t-bg", engine: "codebuddy", background: true}
	if got := bg.RequestToolPermission(t.Context(), agentharness.ToolPermissionRequest{ToolName: "Write"}); got != agentharness.PermissionDeny {
		t.Fatalf("后台任务应默认拒绝工具权限：%v", got)
	}
	if len(requested) != 0 {
		t.Fatalf("后台任务不应发出审批请求：%+v", requested)
	}

	// 单次允许：等待前端决策后放行，并广播请求、结果与轨迹。
	sink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s1", turnID: "t1", engine: "codebuddy"}
	done := make(chan agentharness.PermissionDecision, 1)
	go func() {
		done <- sink.RequestToolPermission(context.Background(), agentharness.ToolPermissionRequest{
			ToolName: "Write", Summary: "Write · summary.md", RiskLevel: "elevated",
		})
	}()
	pending := waitPendingPermission(t, agent, 1)
	reqID := pending[0].RequestID
	if pending[0].ProfileID != profile || pending[0].SessionID != "s1" || pending[0].ToolName != "Write" || pending[0].RiskLevel != "elevated" {
		t.Fatalf("审批请求内容错误：%+v", pending[0])
	}
	if err := agent.ResolveToolPermission(reqID, "bogus"); err == nil {
		t.Fatal("非法审批决策应被拒绝")
	}
	// 模拟另一个空间的等待项：当前空间的用户决策不能放行它，也不应列出它。
	other := make(chan agentharness.PermissionDecision, 1)
	agent.mu.Lock()
	agent.permWaiters["aperm-other"] = &pendingPermWaiter{
		payload: events.AgentPermissionRequestPayload{RequestID: "aperm-other", ProfileID: "other"},
		ch:      other,
	}
	agent.mu.Unlock()
	if got := agent.ListPendingToolPermissions(); len(got) != 1 || got[0].RequestID != reqID {
		t.Fatalf("列出了其他空间的审批请求：%+v", got)
	}
	if err := agent.ResolveToolPermission("aperm-other", string(agentharness.PermissionAllowOnce)); err != nil {
		t.Fatal(err)
	}
	select {
	case decision := <-other:
		t.Fatalf("跨空间审批被错误放行：%v", decision)
	default:
	}
	agent.mu.Lock()
	delete(agent.permWaiters, "aperm-other")
	agent.mu.Unlock()

	if err := agent.ResolveToolPermission(reqID, string(agentharness.PermissionAllowOnce)); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-done:
		if got != agentharness.PermissionAllowOnce {
			t.Fatalf("单次允许结果错误：%v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("等待审批决策超时")
	}
	if agent.hasSessionGrant(profile, "s1", "Write") {
		t.Fatal("单次允许不应升级为本会话授权")
	}
	mu.Lock()
	if len(requested) != 1 || len(resolved) != 1 || resolved[0].Decision != string(agentharness.PermissionAllowOnce) {
		t.Fatalf("审批事件错误：请求=%d 结果=%+v", len(requested), resolved)
	}
	foundAllowed := false
	for _, tr := range traces {
		if tr.ToolName == "Write" && tr.Status == "allowed" {
			foundAllowed = true
		}
	}
	mu.Unlock()
	if !foundAllowed {
		t.Fatal("未记录允许执行的工具轨迹")
	}

	// 本会话允许：后续同一工具直接放行，其他工具仍需审批。
	go func() {
		done <- sink.RequestToolPermission(context.Background(), agentharness.ToolPermissionRequest{ToolName: "Write", Summary: "再次写入"})
	}()
	pending = waitPendingPermission(t, agent, 1)
	if err := agent.ResolveToolPermission(pending[0].RequestID, string(agentharness.PermissionAllowSession)); err != nil {
		t.Fatal(err)
	}
	if got := <-done; got != agentharness.PermissionAllowSession {
		t.Fatalf("本会话允许结果错误：%v", got)
	}
	if !agent.hasSessionGrant(profile, "s1", "Write") {
		t.Fatal("未记录本会话授权")
	}
	if got := sink.RequestToolPermission(context.Background(), agentharness.ToolPermissionRequest{ToolName: "write"}); got != agentharness.PermissionAllowSession {
		t.Fatalf("本会话授权未复用：%v", got)
	}
	if got := agent.ListPendingToolPermissions(); len(got) != 0 {
		t.Fatalf("复用本会话授权时不应再次请求：%+v", got)
	}

	// 会话上下文取消时按超时拒绝并广播 expired。
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		done <- sink.RequestToolPermission(ctx, agentharness.ToolPermissionRequest{ToolName: "WebFetch", Summary: "抓取链接"})
	}()
	pending = waitPendingPermission(t, agent, 1)
	cancel()
	select {
	case got := <-done:
		if got != agentharness.PermissionDeny {
			t.Fatalf("取消后的审批应拒绝：%v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("取消后审批未结束")
	}
	mu.Lock()
	last := resolved[len(resolved)-1]
	mu.Unlock()
	if last.Decision != "expired" || last.RequestID != pending[0].RequestID {
		t.Fatalf("取消后的审批结果事件错误：%+v", last)
	}
}
