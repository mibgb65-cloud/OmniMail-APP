package agentharness

import (
	"encoding/json"
	"errors"
	"strings"
)

type codexTurnAccumulator struct {
	rpc             *stdioRPC
	sink            EventSink
	outcome         TurnOutcome
	contentBuf      strings.Builder
	reasonBuf       strings.Builder
	sawSummaryDelta bool
	turnErr         string
	done            bool
}

func (a *codexTurnAccumulator) handleMessage(msg rpcEnvelope) error {
	if len(msg.ID) > 0 && msg.Method != "" {
		_ = a.rpc.respondError(msg.ID, -32601, "permission denied by OmniMail read-only sandbox")
		return nil
	}
	switch {
	case msg.Method == "item/agentMessage/delta":
		var ev struct{ Delta string }
		if json.Unmarshal(msg.Params, &ev) == nil && ev.Delta != "" {
			a.contentBuf.WriteString(ev.Delta)
			if a.sink != nil {
				a.sink.OnTextDelta(ev.Delta)
			}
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
			errMsg = "模型执行轮次失败"
		}
		return errors.New(errMsg)
	}
	return nil
}

func (a *codexTurnAccumulator) handleReasoningEvent(method string, raw json.RawMessage) {
	if method == "item/reasoning/summaryPartAdded" {
		if a.reasonBuf.Len() > 0 {
			a.reasonBuf.WriteString("\n")
		}
		return
	}
	if method == "item/reasoning/textDelta" && a.sawSummaryDelta {
		return
	}
	var ev struct{ Delta, Text string }
	if json.Unmarshal(raw, &ev) != nil {
		return
	}
	chunk := ev.Delta
	if chunk == "" {
		chunk = ev.Text
	}
	if chunk == "" {
		return
	}
	if method == "item/reasoning/summaryTextDelta" {
		a.sawSummaryDelta = true
	}
	a.reasonBuf.WriteString(chunk)
	if a.sink != nil {
		a.sink.OnReasoningDelta(chunk)
	}
}

func (a *codexTurnAccumulator) handleItemStarted(raw json.RawMessage) {
	var ev struct {
		Item struct{ Type, Tool, Name string } `json:"item"`
	}
	if json.Unmarshal(raw, &ev) != nil || ev.Item.Type != "mcpToolCall" {
		return
	}
	name := firstNonEmpty(ev.Item.Tool, ev.Item.Name)
	if name != "" && a.sink != nil {
		a.sink.OnToolTrace(ToolTraceItem{ToolName: name, Summary: "正在执行 " + name, Status: "running"})
	}
}

func (a *codexTurnAccumulator) handleItemCompleted(raw json.RawMessage) {
	var ev struct {
		Item struct {
			Type, Text, Name, Tool, Server, Status string
			DurationMs                             int64                     `json:"durationMs"`
			Summary                                []string                  `json:"summary"`
			Error                                  *struct{ Message string } `json:"error"`
		} `json:"item"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return
	}
	switch ev.Item.Type {
	case "agentMessage":
		if a.contentBuf.Len() == 0 && ev.Item.Text != "" {
			a.contentBuf.WriteString(ev.Item.Text)
		}
	case "reasoning":
		if a.reasonBuf.Len() == 0 && len(ev.Item.Summary) > 0 {
			a.reasonBuf.WriteString(strings.Join(ev.Item.Summary, "\n"))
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
		tr := ToolTraceItem{ToolName: name, Summary: summary, Status: st, DurationMs: ev.Item.DurationMs}
		a.outcome.ToolTraces = append(a.outcome.ToolTraces, tr)
		if a.sink != nil && (st == "denied" || ev.Item.Server != "omnimail") {
			a.sink.OnToolTrace(tr)
		}
	}
}

func parseCodexMcpToolEvent(method string, raw json.RawMessage) (ToolTraceItem, bool) {
	var ev struct {
		ToolName, Name, Summary, Status string
		DurationMs                      int64 `json:"durationMs"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return ToolTraceItem{}, false
	}
	name := firstNonEmpty(ev.ToolName, ev.Name)
	if name == "" {
		return ToolTraceItem{}, false
	}
	st := ev.Status
	if st == "" {
		st = "allowed"
		if strings.HasSuffix(method, "/started") {
			st = "running"
		}
	}
	return ToolTraceItem{ToolName: name, Summary: strings.TrimSpace(ev.Summary), Status: st, DurationMs: ev.DurationMs}, true
}
