package agentharness

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

type codexTurnAccumulator struct {
	activeID            string
	messages            map[string]string
	messageIDs          []string
	progress            CodexProgress
	notify              func(CodexProgress)
	ctx                 context.Context
	profileDir          string
	workDir             string
	advancedPermissions bool
	rpc                 *stdioRPC
	sink                EventSink
	outcome             TurnOutcome
	contentBuf          strings.Builder
	reasonBuf           strings.Builder
	sawSummaryDelta     bool
	reasoningItem       string
	reasoningPart       int
	pendingReasonBreak  bool
	turnErr             string
	done                bool
}

func (a *codexTurnAccumulator) handleMessage(msg rpcEnvelope) error {
	if len(msg.ID) > 0 && msg.Method != "" {
		if msg.Method == "item/tool/requestUserInput" {
			err := a.askUser(msg)
			a.report()
			return err
		}
		a.handleCodexApprovalRequest(msg)
		return nil
	}
	if !a.accepts(msg) {
		return nil
	}
	switch {
	case msg.Method == "turn/plan/updated" || msg.Method == "thread/tokenUsage/updated" || msg.Method == "mcpServer/startupStatus/updated":
		a.progressEvent(msg)
	case msg.Method == "item/agentMessage/delta":
		var ev struct{ ItemID, Delta string }
		if json.Unmarshal(msg.Params, &ev) == nil {
			a.updateText(ev.ItemID, ev.Delta, false)
		}
	case strings.HasPrefix(msg.Method, "item/reasoning/"):
		a.handleReasoningEvent(msg.Method, msg.Params)
	case strings.HasPrefix(msg.Method, "item/mcpToolCall/"):
		if tr, ok := parseCodexMcpToolEvent(msg.Method, msg.Params); ok {
			a.outcome.ToolTraces = append(a.outcome.ToolTraces, tr)
			if a.sink != nil {
				a.sink.OnToolTrace(tr)
			}
		}
	case msg.Method == "item/started":
		a.handleItemStarted(msg.Params)
	case msg.Method == "item/completed":
		a.handleItemCompleted(msg.Params)
	case msg.Method == "error":
		a.captureTurnError(msg.Params)
	case msg.Method == "turn/completed":
		return a.handleTurnCompleted(msg.Params)
	}
	return nil
}

func (a *codexTurnAccumulator) captureTurnError(raw json.RawMessage) {
	var ev struct {
		Message string                    `json:"message"`
		Error   *struct{ Message string } `json:"error"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return
	}
	if ev.Error != nil && strings.TrimSpace(ev.Error.Message) != "" {
		a.turnErr = strings.TrimSpace(ev.Error.Message)
	} else if strings.TrimSpace(ev.Message) != "" {
		a.turnErr = strings.TrimSpace(ev.Message)
	}
}

func (a *codexTurnAccumulator) handleTurnCompleted(raw json.RawMessage) error {
	var ev struct {
		Turn struct {
			ID, Status string
			Error      *struct{ Message string } `json:"error"`
		} `json:"turn"`
	}
	_ = json.Unmarshal(raw, &ev)
	a.done = true
	if ev.Turn.Status == "interrupted" || ev.Turn.Status == "cancelled" {
		a.outcome.Interrupted = true
		return nil
	}
	if ev.Turn.Status == "failed" {
		errMsg := a.turnErr
		if ev.Turn.Error != nil && strings.TrimSpace(ev.Turn.Error.Message) != "" {
			errMsg = strings.TrimSpace(ev.Turn.Error.Message)
		}
		if errMsg == "" {
			errMsg = "模型运行失败，请重试"
		}
		return errors.New(errMsg)
	}
	return nil
}

func (a *codexTurnAccumulator) handleItemStarted(raw json.RawMessage) {
	var ev struct {
		Item struct{ ID, Type, Tool, Name, Server string } `json:"item"`
	}
	if json.Unmarshal(raw, &ev) != nil || ev.Item.Type != "mcpToolCall" {
		return
	}
	name := firstNonEmpty(ev.Item.Tool, ev.Item.Name)
	if name != "" && a.sink != nil && ev.Item.Server != "omnimail" {
		a.sink.OnToolTrace(ToolTraceItem{CallID: ev.Item.ID, ToolName: name, Summary: "正在执行 " + name, Status: "running"})
	}
}

func (a *codexTurnAccumulator) handleItemCompleted(raw json.RawMessage) {
	var ev struct {
		Item struct {
			ID, Type, Text, Name, Tool, Server, Status string
			DurationMs                                 int64                     `json:"durationMs"`
			Summary                                    []string                  `json:"summary"`
			Error                                      *struct{ Message string } `json:"error"`
		} `json:"item"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return
	}
	switch ev.Item.Type {
	case "agentMessage":
		a.updateText(ev.Item.ID, ev.Item.Text, true)
	case "reasoning":
		if len(ev.Item.Summary) > 0 && (a.reasonBuf.Len() == 0 || ev.Item.ID != "" && a.reasoningItem != "" && ev.Item.ID != a.reasoningItem) {
			a.appendReasoning(ev.Item.ID, 0, strings.Join(ev.Item.Summary, "\n\n"))
		}
	case "mcpToolCall":
		name := firstNonEmpty(ev.Item.Tool, ev.Item.Name)
		if name == "" {
			return
		}
		st, summary := "allowed", "MCP 工具调用"
		if ev.Item.Status == "failed" {
			st, summary = "denied", "MCP 工具调用未完成"
			if ev.Item.Error != nil && strings.TrimSpace(ev.Item.Error.Message) != "" {
				summary = strings.TrimSpace(ev.Item.Error.Message)
			}
		}
		tr := ToolTraceItem{CallID: ev.Item.ID, ToolName: name, Summary: summary, Status: st, DurationMs: ev.Item.DurationMs}
		a.outcome.ToolTraces = append(a.outcome.ToolTraces, tr)
		if a.sink != nil && (st == "denied" || ev.Item.Server != "omnimail") {
			a.sink.OnToolTrace(tr)
		}
	}
}
