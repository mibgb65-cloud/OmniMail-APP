package services

import (
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

type serviceTurnSink struct {
	svc       *AgentService
	profileID string
	sessionID string
	turnID    string
	engine    string
}

func (k *serviceTurnSink) OnReasoningDelta(delta string) {
	k.svc.emitTurnDelta(k.profileID, k.sessionID, k.turnID, k.engine, "running", "", delta, "", "", 0)
}

func (k *serviceTurnSink) OnTextDelta(delta string) {
	k.svc.emitTurnDelta(k.profileID, k.sessionID, k.turnID, k.engine, "running", delta, "", "", "", 0)
}

func (k *serviceTurnSink) OnToolTrace(trace agentharness.ToolTraceItem) {
	if strings.HasPrefix(trace.ToolName, "mcp__omnimail__") {
		return
	}
	if k.svc.bus != nil {
		k.svc.bus.Emit(events.AgentToolTrace, events.AgentToolTracePayload{
			ProfileID:  k.profileID,
			SessionID:  k.sessionID,
			TurnID:     k.turnID,
			Engine:     k.engine,
			ToolName:   trace.ToolName,
			Summary:    trace.Summary,
			Status:     trace.Status,
			DurationMs: trace.DurationMs,
			DraftID:    trace.DraftID,
			ApprovalID: trace.ApprovalID,
			CreatedAt:  time.Now().UnixMilli(),
		})
	}
}

func (s *AgentService) onBusEvent(name string, payload any) {
	if name != events.AgentToolTrace {
		return
	}
	p, ok := payload.(events.AgentToolTracePayload)
	if !ok || p.TurnID == "" {
		return
	}
	s.mu.Lock()
	if buf, exists := s.traceBufs[p.TurnID]; exists {
		s.traceBufs[p.TurnID] = append(buf, agentharness.ToolTraceItem{
			ToolName:   p.ToolName,
			Summary:    p.Summary,
			Status:     p.Status,
			DurationMs: p.DurationMs,
			DraftID:    p.DraftID,
			ApprovalID: p.ApprovalID,
		})
	}
	s.mu.Unlock()
}

func (s *AgentService) mergeRecordedTraces(turnID string, drvTraces []agentharness.ToolTraceItem) []agentharness.ToolTraceItem {
	s.mu.Lock()
	recorded := append([]agentharness.ToolTraceItem(nil), s.traceBufs[turnID]...)
	s.mu.Unlock()
	if len(recorded) > 0 {
		seen := make(map[string]bool, len(recorded))
		for _, r := range recorded {
			seen[r.ToolName] = true
		}
		for _, dt := range drvTraces {
			if !seen[dt.ToolName] {
				recorded = append(recorded, dt)
			}
		}
		return recorded
	}
	if drvTraces == nil {
		return []agentharness.ToolTraceItem{}
	}
	return drvTraces
}

func (s *AgentService) emitTurnDelta(profileID, sessionID, turnID, engine, status, contentDelta, reasoningDelta, remoteSessionID, errMsg string, durMs int64) {
	if s.bus == nil {
		return
	}
	s.bus.Emit(events.AgentTurnDelta, events.AgentTurnDeltaPayload{
		ProfileID:       profileID,
		SessionID:       sessionID,
		TurnID:          turnID,
		Engine:          engine,
		Status:          status,
		ContentDelta:    contentDelta,
		ReasoningDelta:  reasoningDelta,
		RemoteSessionID: remoteSessionID,
		ErrorMessage:    errMsg,
		DurationMs:      durMs,
	})
}

func ensureAgentSessionForTurn(sess *profilemgr.Session, sessionID, engine, prompt, kbDir string) (agentharness.AgentSessionDTO, error) {
	title := deriveSessionTitle(prompt)
	if strings.TrimSpace(sessionID) != "" {
		existing, err := agentharness.GetSession(sess.DB, sessionID)
		if err == nil && existing.Engine == engine {
			if existing.Title == "新建智能体会话" || existing.Title == "" {
				existing.Title = title
				_ = agentharness.UpdateSessionMeta(sess.DB, existing.ID, existing.Title, existing.RemoteSessionID, kbDir)
			}
			return existing, nil
		}
	}
	return agentharness.CreateSession(sess.DB, engine, title, kbDir)
}

func deriveSessionTitle(prompt string) string {
	cleaned := strings.TrimSpace(prompt)
	if strings.HasPrefix(cleaned, "/") {
		if idx := strings.IndexAny(cleaned, " \n\t"); idx > 0 {
			cleaned = strings.TrimSpace(cleaned[idx+1:])
		}
	}
	runes := []rune(cleaned)
	if len(runes) == 0 {
		return "智能体协同会话"
	}
	if len(runes) > 28 {
		return string(runes[:28]) + "…"
	}
	return string(runes)
}

func resolveSkillInstruction(kbDir, explicitSkillID, prompt string) (string, string) {
	scan, _ := agentharness.ScanKnowledgeDirectory(kbDir)
	targetID := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(explicitSkillID)), "/")
	if targetID == "" && strings.HasPrefix(strings.TrimSpace(prompt), "/") {
		first := strings.Fields(strings.TrimSpace(prompt))[0]
		targetID = strings.TrimPrefix(strings.ToLower(first), "/")
	}
	if targetID == "" {
		return "", ""
	}
	for _, sk := range scan.Skills {
		if sk.ID == targetID {
			return sk.ID, sk.Prompt
		}
	}
	return targetID, ""
}
