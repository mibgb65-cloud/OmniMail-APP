package agentharness

import (
	"encoding/json"
	"strings"
)

type PlanStep struct {
	Step   string `json:"step"`
	Status string `json:"status"`
}

type TokenUsage struct {
	Input     int64 `json:"inputTokens"`
	Cached    int64 `json:"cachedInputTokens"`
	Output    int64 `json:"outputTokens"`
	Reasoning int64 `json:"reasoningOutputTokens"`
	Total     int64 `json:"totalTokens"`
}

type CodexProgress struct {
	Omni            *OmniProgress   `json:"omni,omitempty"`
	ConnectionStage string          `json:"connectionStage,omitempty"`
	Questions       []CodexQuestion `json:"questions,omitempty"`
	RequestID       string          `json:"requestId,omitempty"`
	Plan            []PlanStep      `json:"plan,omitempty"`
	Explanation     string          `json:"explanation,omitempty"`
	Usage           *TokenUsage     `json:"usage,omitempty"`
	Window          int64           `json:"window,omitempty"`
	McpStatus       string          `json:"mcpStatus,omitempty"`
	CanSteer        bool            `json:"canSteer"`
}

func (a *codexTurnAccumulator) connecting(stage string) {
	a.progress.ConnectionStage = stage
	a.report()
}

func (a *codexTurnAccumulator) report() {
	if a.notify != nil {
		a.notify(a.progress)
	}
}

func (a *codexTurnAccumulator) handleStartup(msg rpcEnvelope) error {
	if len(msg.ID) > 0 && msg.Method != "" {
		return a.rpc.respondError(msg.ID, -32601, "unsupported request during startup")
	}
	if msg.Method == "mcpServer/startupStatus/updated" && a.accepts(msg) {
		a.progressEvent(msg)
	}
	return nil
}

func (a *codexTurnAccumulator) progressEvent(msg rpcEnvelope) {
	switch msg.Method {
	case "turn/plan/updated":
		var event struct {
			Plan        []PlanStep
			Explanation string
		}
		if json.Unmarshal(msg.Params, &event) != nil {
			return
		}
		a.progress.Plan = event.Plan
		a.progress.Explanation = event.Explanation
	case "thread/tokenUsage/updated":
		var event struct {
			TokenUsage struct {
				Last               *TokenUsage
				ModelContextWindow int64
			}
		}
		if json.Unmarshal(msg.Params, &event) != nil || event.TokenUsage.Last == nil {
			return
		}
		a.progress.Usage = event.TokenUsage.Last
		a.progress.Window = event.TokenUsage.ModelContextWindow
	case "mcpServer/startupStatus/updated":
		var event struct{ Server, Name, Status string }
		if json.Unmarshal(msg.Params, &event) != nil || firstNonEmpty(event.Name, event.Server) != "omnimail" {
			return
		}
		a.progress.McpStatus = event.Status
	default:
		return
	}
	a.report()
}

func (a *codexTurnAccumulator) accepts(msg rpcEnvelope) bool {
	if msg.Method == "" {
		return false
	}
	var ids struct {
		ThreadID, TurnID string
		Turn             struct{ ID string }
	}
	if json.Unmarshal(msg.Params, &ids) != nil {
		return false
	}
	if ids.ThreadID != "" && a.outcome.RemoteSessionID != "" && ids.ThreadID != a.outcome.RemoteSessionID {
		return false
	}
	id := firstNonEmpty(ids.TurnID, ids.Turn.ID)
	if msg.Method == "turn/started" && a.activeID == "" {
		a.activeID = id
	}
	return a.activeID == "" || id == "" || id == a.activeID
}

func ValidEffort(value string) bool {
	switch strings.TrimSpace(value) {
	case "", "none", "minimal", "low", "medium", "high", "xhigh", "ultra":
		return true
	}
	return false
}
