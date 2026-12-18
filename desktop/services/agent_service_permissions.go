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

const agentPermWaitTimeout = 5 * time.Minute

type pendingPermWaiter struct {
	payload events.AgentPermissionRequestPayload
	ch      chan agentharness.PermissionDecision
}

func (k *serviceTurnSink) RequestToolPermission(ctx context.Context, req agentharness.ToolPermissionRequest) agentharness.PermissionDecision {
	if k.background {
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

	k.svc.mu.Lock()
	k.svc.permWaiters[reqID] = &pendingPermWaiter{payload: payload, ch: ch}
	k.svc.mu.Unlock()

	if k.svc.bus != nil {
		k.svc.bus.Emit(events.AgentPermissionRequest, payload)
	}

	var decision agentharness.PermissionDecision
	resolvedTag := "deny"
	timer := time.NewTimer(agentPermWaitTimeout)
	defer timer.Stop()

	select {
	case d := <-ch:
		decision = d
		resolvedTag = string(d)
	case <-ctx.Done():
		decision = agentharness.PermissionDeny
		resolvedTag = "expired"
	case <-timer.C:
		decision = agentharness.PermissionDeny
		resolvedTag = "expired"
	}

	k.svc.mu.Lock()
	delete(k.svc.permWaiters, reqID)
	k.svc.mu.Unlock()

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
	if ok && dec == string(agentharness.PermissionAllowSession) {
		s.sessionGrants[sessionGrantKey(waiter.payload.ProfileID, waiter.payload.SessionID, waiter.payload.ToolName)] = true
	}
	s.mu.Unlock()

	if !ok {
		return nil
	}
	select {
	case waiter.ch <- agentharness.PermissionDecision(dec):
	default:
	}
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
