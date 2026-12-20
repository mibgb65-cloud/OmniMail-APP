package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

var agentPermWaitTimeout = 5 * time.Minute

type pendingPermWaiter struct {
	payload       events.AgentPermissionRequestPayload
	ch            chan agentharness.PermissionDecision
	ctx           context.Context
	expiresAt     time.Time
	done, expired bool
	decision      agentharness.PermissionDecision
}

func (k *serviceTurnSink) RequestToolPermission(ctx context.Context, req agentharness.ToolPermissionRequest) agentharness.PermissionDecision {
	if k.background {
		return agentharness.PermissionDeny
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return agentharness.PermissionDeny
	}
	toolKey := strings.TrimSpace(req.ToolName)
	if k.svc.hasSessionGrant(k.profileID, k.sessionID, toolKey) {
		k.emitDecisionTrace(toolKey, "本会话已授权运行 · "+req.Summary, "allowed")
		return agentharness.PermissionAllowSession
	}

	reqID := newPermRequestID()
	payload := events.AgentPermissionRequestPayload{
		RequestID: reqID,
		ProfileID: k.profileID,
		SessionID: k.sessionID,
		TurnID:    k.turnID,
		Engine:    k.engine,
		ToolName:  toolKey,
		Summary:   req.Summary,
		Detail:    req.Detail,
		RiskLevel: req.RiskLevel,
		CreatedAt: time.Now().UnixMilli(),
	}
	ch := make(chan agentharness.PermissionDecision, 1)
	expiresAt := time.Now().Add(agentPermWaitTimeout)
	waiter := &pendingPermWaiter{payload: payload, ch: ch, ctx: ctx, expiresAt: expiresAt}

	k.svc.mu.Lock()
	k.svc.permWaiters[reqID] = waiter
	k.svc.mu.Unlock()

	if k.svc.bus != nil {
		k.svc.bus.Emit(events.AgentPermissionRequest, payload)
	}

	timer := time.NewTimer(time.Until(expiresAt))
	defer timer.Stop()
	select {
	case <-ch:
	case <-ctx.Done():
	case <-timer.C:
	}
	decision, resolvedTag := k.finishWaiter(reqID, waiter)

	if k.svc.bus != nil {
		k.svc.bus.Emit(events.AgentPermissionResolved, events.AgentPermissionResolvedPayload{
			RequestID: reqID,
			ProfileID: k.profileID,
			SessionID: k.sessionID,
			TurnID:    k.turnID,
			Decision:  resolvedTag,
		})
	}
	if decision == agentharness.PermissionAllowOnce || decision == agentharness.PermissionAllowSession {
		k.emitDecisionTrace(toolKey, "用户已允许运行 · "+req.Summary, "allowed")
	}
	return decision
}

// finishWaiter 与 ResolveToolPermission 在锁下竞争：取消/超时先到清理并标记过期，决定先到沿用已接受结果。
func (k *serviceTurnSink) finishWaiter(reqID string, waiter *pendingPermWaiter) (agentharness.PermissionDecision, string) {
	k.svc.mu.Lock()
	defer k.svc.mu.Unlock()
	if !waiter.done {
		delete(k.svc.permWaiters, reqID)
		waiter.done = true
		waiter.expired = true
		waiter.decision = agentharness.PermissionDeny
	}
	if waiter.expired {
		return agentharness.PermissionDeny, "expired"
	}
	return waiter.decision, string(waiter.decision)
}

func (k *serviceTurnSink) emitDecisionTrace(toolName, summary, status string) {
	if k.svc.bus == nil {
		return
	}
	k.svc.bus.Emit(events.AgentToolTrace, events.AgentToolTracePayload{
		ProfileID: k.profileID, SessionID: k.sessionID, TurnID: k.turnID, Engine: k.engine,
		ToolName: toolName, Summary: summary, Status: status, CreatedAt: time.Now().UnixMilli(),
	})
}

func (s *AgentService) ResolveToolPermission(requestID string, decision string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	id := strings.TrimSpace(requestID)
	dec := strings.TrimSpace(decision)
	if id == "" || (dec != string(agentharness.PermissionAllowOnce) &&
		dec != string(agentharness.PermissionAllowSession) &&
		dec != string(agentharness.PermissionDeny)) {
		return apperr.New(apperr.CodeInvalidInput, "无效的工具授权决策参数")
	}

	s.mu.Lock()
	waiter, ok := s.permWaiters[id]
	if ok && waiter.payload.ProfileID != sess.Meta.ID {
		ok = false
	}
	if ok {
		// 原子消费首个有效决定；在锁内确认请求上下文和有效期，已取消或过期时只标记过期。
		delete(s.permWaiters, id)
		waiter.done = true
		now := time.Now()
		invalid := (waiter.ctx != nil && waiter.ctx.Err() != nil) ||
			(!waiter.expiresAt.IsZero() && !now.Before(waiter.expiresAt))
		if invalid {
			waiter.expired = true
			waiter.decision = agentharness.PermissionDeny
		} else {
			waiter.decision = agentharness.PermissionDecision(dec)
			if dec == string(agentharness.PermissionAllowSession) {
				s.sessionGrants[sessionGrantKey(waiter.payload.ProfileID, waiter.payload.SessionID, waiter.payload.ToolName)] = true
			}
		}
		if waiter.ch != nil {
			waiter.ch <- waiter.decision
		}
	}
	s.mu.Unlock()
	return nil
}

func (s *AgentService) ListPendingToolPermissions() []events.AgentPermissionRequestPayload {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return []events.AgentPermissionRequestPayload{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]events.AgentPermissionRequestPayload, 0, len(s.permWaiters))
	for _, w := range s.permWaiters {
		if w.payload.ProfileID == sess.Meta.ID {
			out = append(out, w.payload)
		}
	}
	return out
}

func (s *AgentService) hasSessionGrant(profileID, sessionID, toolName string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessionGrants[sessionGrantKey(profileID, sessionID, toolName)]
}

func (s *AgentService) clearSessionGrants(profileID, sessionID string) {
	prefix := profileID + "\x00" + sessionID + "\x00"
	s.mu.Lock()
	for k := range s.sessionGrants {
		if strings.HasPrefix(k, prefix) {
			delete(s.sessionGrants, k)
		}
	}
	s.mu.Unlock()
}

func sessionGrantKey(profileID, sessionID, toolName string) string {
	return profileID + "\x00" + sessionID + "\x00" + strings.ToLower(strings.TrimSpace(toolName))
}

func newPermRequestID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "aperm-" + hex.EncodeToString(b[:])
}
