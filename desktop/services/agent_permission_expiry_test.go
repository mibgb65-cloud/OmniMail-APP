package services

import (
	"context"
	"sync"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/events"
)

func TestPermissionCancelInsideRequestHandlerRejectsImmediateDecision(t *testing.T) {
	contacts, sess := directoryFixture(t)
	profile := sess.Meta.ID
	bus := events.NewBus()
	agent := NewAgentService(contacts.mgr, nil, bus)
	ctx, cancel := context.WithCancel(context.Background())
	var mu sync.Mutex
	requests := 0
	var resolved []events.AgentPermissionResolvedPayload
	bus.Subscribe(func(name string, payload any) {
		switch name {
		case events.AgentPermissionRequest:
			req := payload.(events.AgentPermissionRequestPayload)
			mu.Lock()
			requests++
			n := requests
			mu.Unlock()
			if n == 1 {
				cancel()
				if ctx.Err() != context.Canceled {
					t.Errorf("订阅器内取消未生效：%v", ctx.Err())
				}
				if err := agent.ResolveToolPermission(req.RequestID, string(agentharness.PermissionAllowSession)); err != nil {
					t.Errorf("resolve: %v", err)
				}
				return
			}
			if err := agent.ResolveToolPermission(req.RequestID, string(agentharness.PermissionDeny)); err != nil {
				t.Errorf("resolve second: %v", err)
			}
		case events.AgentPermissionResolved:
			mu.Lock()
			resolved = append(resolved, payload.(events.AgentPermissionResolvedPayload))
			mu.Unlock()
		}
	})
	sink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-cancel-handler", turnID: "t1", engine: "codebuddy"}
	first := sink.RequestToolPermission(ctx, agentharness.ToolPermissionRequest{ToolName: "Write", Summary: "取消后立即决策"})
	if first != agentharness.PermissionDeny {
		t.Fatalf("已取消请求不应接受允许：%v", first)
	}
	if agent.hasSessionGrant(profile, "s-cancel-handler", "Write") {
		t.Fatal("已取消请求的迟到会话许可产生了持久授权")
	}
	if pending := agent.ListPendingToolPermissions(); len(pending) != 0 {
		t.Fatalf("取消后仍残留等待项：%+v", pending)
	}
	nextSink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-cancel-handler", turnID: "t2", engine: "codebuddy"}
	if next := nextSink.RequestToolPermission(t.Context(), agentharness.ToolPermissionRequest{ToolName: "Write", Summary: "下一轮"}); next != agentharness.PermissionDeny {
		t.Fatalf("下一轮应重新审批且被拒绝：%v", next)
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 2 {
		t.Fatalf("下一轮未重新发起审批：requests=%d", requests)
	}
	if len(resolved) != 2 || resolved[0].Decision != "expired" || resolved[1].Decision != string(agentharness.PermissionDeny) {
		t.Fatalf("取消与重新审批事件错误：%+v", resolved)
	}
}

func TestPermissionExpiryRejectsLateDecisionAndReapproves(t *testing.T) {
	oldTimeout := agentPermWaitTimeout
	agentPermWaitTimeout = 30 * time.Millisecond
	defer func() { agentPermWaitTimeout = oldTimeout }()
	contacts, sess := directoryFixture(t)
	profile := sess.Meta.ID
	bus := events.NewBus()
	agent := NewAgentService(contacts.mgr, nil, bus)
	var mu sync.Mutex
	requests := 0
	var resolved []events.AgentPermissionResolvedPayload
	bus.Subscribe(func(name string, payload any) {
		switch name {
		case events.AgentPermissionRequest:
			req := payload.(events.AgentPermissionRequestPayload)
			mu.Lock()
			requests++
			n := requests
			mu.Unlock()
			if n == 1 {
				time.Sleep(90 * time.Millisecond)
				if err := agent.ResolveToolPermission(req.RequestID, string(agentharness.PermissionAllowSession)); err != nil {
					t.Errorf("resolve expired: %v", err)
				}
				return
			}
			if err := agent.ResolveToolPermission(req.RequestID, string(agentharness.PermissionDeny)); err != nil {
				t.Errorf("resolve second: %v", err)
			}
		case events.AgentPermissionResolved:
			mu.Lock()
			resolved = append(resolved, payload.(events.AgentPermissionResolvedPayload))
			mu.Unlock()
		}
	})
	sink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-expire", turnID: "t1", engine: "codebuddy"}
	if got := sink.RequestToolPermission(t.Context(), agentharness.ToolPermissionRequest{ToolName: "WebFetch", Summary: "过期后决策"}); got != agentharness.PermissionDeny {
		t.Fatalf("过期请求不应接受允许：%v", got)
	}
	if agent.hasSessionGrant(profile, "s-expire", "WebFetch") {
		t.Fatal("过期后迟到许可产生了持久授权")
	}
	agentPermWaitTimeout = oldTimeout
	nextSink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-expire", turnID: "t2", engine: "codebuddy"}
	if got := nextSink.RequestToolPermission(t.Context(), agentharness.ToolPermissionRequest{ToolName: "WebFetch", Summary: "下一轮"}); got != agentharness.PermissionDeny {
		t.Fatalf("过期后下一轮应重新审批：%v", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 2 {
		t.Fatalf("过期后未重新发起审批：requests=%d", requests)
	}
	if len(resolved) != 2 || resolved[0].Decision != "expired" || resolved[1].Decision != string(agentharness.PermissionDeny) {
		t.Fatalf("过期与重新审批事件错误：%+v", resolved)
	}
}

func TestPermissionResolvedBeforeCancelStaysValidAndCanceledContextDoesNotReuseGrant(t *testing.T) {
	contacts, sess := directoryFixture(t)
	profile := sess.Meta.ID
	bus := events.NewBus()
	agent := NewAgentService(contacts.mgr, nil, bus)
	ctx, cancel := context.WithCancel(context.Background())
	bus.Subscribe(func(name string, payload any) {
		if name != events.AgentPermissionRequest {
			return
		}
		req := payload.(events.AgentPermissionRequestPayload)
		if err := agent.ResolveToolPermission(req.RequestID, string(agentharness.PermissionAllowSession)); err != nil {
			t.Errorf("resolve: %v", err)
		}
		cancel()
	})
	sink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-before-cancel", turnID: "t1", engine: "codebuddy"}
	if got := sink.RequestToolPermission(ctx, agentharness.ToolPermissionRequest{ToolName: "Write", Summary: "先决策后取消"}); got != agentharness.PermissionAllowSession {
		t.Fatalf("取消前已生效的决定应保留：%v", got)
	}
	if !agent.hasSessionGrant(profile, "s-before-cancel", "Write") {
		t.Fatal("取消前生效的会话授权丢失")
	}
	canceled, stop := context.WithCancel(context.Background())
	stop()
	if got := sink.RequestToolPermission(canceled, agentharness.ToolPermissionRequest{ToolName: "Write", Summary: "已取消上下文"}); got != agentharness.PermissionDeny {
		t.Fatalf("已有取消上下文不应复用会话授权：%v", got)
	}
}
