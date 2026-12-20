package services

import (
	"context"
	"sync"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/events"
)

func TestPermissionFirstDecisionWinsAndDenyDoesNotLeakGrant(t *testing.T) {
	contacts, sess := directoryFixture(t)
	profile := sess.Meta.ID
	bus := events.NewBus()
	agent := NewAgentService(contacts.mgr, nil, bus)

	var mu sync.Mutex
	decisions := map[string][]string{
		"s-deny-late":    {string(agentharness.PermissionDeny), string(agentharness.PermissionAllowSession)},
		"s-once-late":    {string(agentharness.PermissionAllowOnce), string(agentharness.PermissionAllowSession)},
		"s-session-late": {string(agentharness.PermissionAllowSession), string(agentharness.PermissionDeny)},
	}
	resolved := map[string]string{}
	bus.Subscribe(func(name string, payload any) {
		switch name {
		case events.AgentPermissionRequest:
			req := payload.(events.AgentPermissionRequestPayload)
			mu.Lock()
			list := append([]string(nil), decisions[req.SessionID]...)
			mu.Unlock()
			for _, decision := range list {
				if err := agent.ResolveToolPermission(req.RequestID, decision); err != nil {
					t.Errorf("resolve %s: %v", decision, err)
				}
			}
		case events.AgentPermissionResolved:
			res := payload.(events.AgentPermissionResolvedPayload)
			mu.Lock()
			resolved[res.SessionID] = res.Decision
			mu.Unlock()
		}
	})

	cases := []struct {
		session string
		tool    string
		want    agentharness.PermissionDecision
		grant   bool
	}{
		{"s-deny-late", "Write", agentharness.PermissionDeny, false},
		{"s-once-late", "Write", agentharness.PermissionAllowOnce, false},
		{"s-session-late", "Write", agentharness.PermissionAllowSession, true},
	}
	for _, tc := range cases {
		sink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: tc.session, turnID: "t-" + tc.session, engine: "codebuddy"}
		got := sink.RequestToolPermission(t.Context(), agentharness.ToolPermissionRequest{ToolName: tc.tool, Summary: "race"})
		if got != tc.want {
			t.Fatalf("%s 首个有效决定未生效：got=%v want=%v", tc.session, got, tc.want)
		}
		if agent.hasSessionGrant(profile, tc.session, tc.tool) != tc.grant {
			t.Fatalf("%s 会话授权状态错误：got=%v want=%v", tc.session, agent.hasSessionGrant(profile, tc.session, tc.tool), tc.grant)
		}
		if pending := agent.ListPendingToolPermissions(); len(pending) != 0 {
			t.Fatalf("%s 决定消费后仍残留等待项：%+v", tc.session, pending)
		}
		mu.Lock()
		decision := resolved[tc.session]
		mu.Unlock()
		if decision != string(tc.want) {
			t.Fatalf("%s 广播的决定不是首个有效决定：%s", tc.session, decision)
		}
	}
	// 单次允许后即使出现迟到的本会话许可，也不能产生持久授权。
	if got := (&serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-once-late", turnID: "t2", engine: "codebuddy"}).
		RequestToolPermission(t.Context(), agentharness.ToolPermissionRequest{ToolName: "Write"}); got != agentharness.PermissionAllowOnce {
		t.Fatalf("迟到会话许可污染了后续请求：%v", got)
	}
}

func TestPermissionCancelRejectsLateSessionGrant(t *testing.T) {
	contacts, sess := directoryFixture(t)
	profile := sess.Meta.ID
	bus := events.NewBus()
	agent := NewAgentService(contacts.mgr, nil, bus)
	var mu sync.Mutex
	var resolved []events.AgentPermissionResolvedPayload
	bus.Subscribe(func(name string, payload any) {
		if name == events.AgentPermissionResolved {
			mu.Lock()
			resolved = append(resolved, payload.(events.AgentPermissionResolvedPayload))
			mu.Unlock()
		}
	})
	sink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-cancel", turnID: "t-cancel", engine: "codebuddy"}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan agentharness.PermissionDecision, 1)
	go func() {
		done <- sink.RequestToolPermission(ctx, agentharness.ToolPermissionRequest{ToolName: "WebFetch", Summary: "取消竞态"})
	}()
	pending := waitPendingPermission(t, agent, 1)
	reqID := pending[0].RequestID
	cancel()
	select {
	case got := <-done:
		if got != agentharness.PermissionDeny {
			t.Fatalf("取消后的审批应拒绝：%v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("取消后审批未结束")
	}
	if err := agent.ResolveToolPermission(reqID, string(agentharness.PermissionAllowSession)); err != nil {
		t.Fatal(err)
	}
	if err := agent.ResolveToolPermission(reqID, string(agentharness.PermissionAllowOnce)); err != nil {
		t.Fatal(err)
	}
	if agent.hasSessionGrant(profile, "s-cancel", "WebFetch") {
		t.Fatal("取消后迟到的会话许可不应产生授权")
	}
	if pending := agent.ListPendingToolPermissions(); len(pending) != 0 {
		t.Fatalf("取消后仍残留等待项：%+v", pending)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(resolved) != 1 || resolved[0].RequestID != reqID || resolved[0].Decision != "expired" {
		t.Fatalf("取消后的审批结果事件错误：%+v", resolved)
	}
}
