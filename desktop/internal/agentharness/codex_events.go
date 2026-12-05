package agentharness

import (
	"encoding/json"
	"strings"
)

func codexEnsureThread(rpc *stdioRPC, req TurnRequest, cwd string) (string, error) {
	devInstr := BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt)
	mcpCfg := map[string]any{
		"omnimail": map[string]any{
			"transport": "http",
			"url":       req.McpEndpointURL,
			"headers":   map[string]string{"Authorization": "Bearer " + req.McpBearerToken},
		},
	}
	threadID := strings.TrimSpace(req.RemoteSessionID)
	if threadID != "" {
		var resumed struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		if err := rpc.call("thread/resume", map[string]any{
			"threadId": threadID, "sandbox": "read-only", "approvalPolicy": "never", "mcpServers": mcpCfg,
		}, false, &resumed, nil); err == nil && resumed.Thread.ID != "" {
			return resumed.Thread.ID, nil
		}
	}
	var started struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
	}
	if err := rpc.call("thread/start", map[string]any{
		"sandbox": "read-only", "approvalPolicy": "never", "cwd": cwd,
		"developerInstructions": devInstr, "mcpServers": mcpCfg,
	}, false, &started, nil); err != nil || started.Thread.ID == "" {
		return "", ErrProtocolFailed
	}
	return started.Thread.ID, nil
}

type codexTurnAccumulator struct {
	rpc        *stdioRPC
	sink       EventSink
	outcome    TurnOutcome
	contentBuf strings.Builder
	reasonBuf  strings.Builder
	done       bool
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
		var ev struct {
			Delta string `json:"delta"`
			Text  string `json:"text"`
		}
		if json.Unmarshal(msg.Params, &ev) == nil {
			chunk := ev.Delta
			if chunk == "" {
				chunk = ev.Text
			}
			if chunk != "" {
				a.reasonBuf.WriteString(chunk)
				if a.sink != nil {
					a.sink.OnReasoningDelta(chunk)
				}
			}
		}
	case strings.HasPrefix(msg.Method, "item/mcpToolCall/"):
		if tr, ok := parseCodexMcpToolEvent(msg.Method, msg.Params); ok {
			a.outcome.ToolTraces = append(a.outcome.ToolTraces, tr)
			if a.sink != nil {
				a.sink.OnToolTrace(tr)
			}
		}
	case msg.Method == "item/completed":
		var ev struct {
			Item struct {
				Type, Text, Name string
			} `json:"item"`
		}
		if json.Unmarshal(msg.Params, &ev) == nil {
			if ev.Item.Type == "agentMessage" && a.contentBuf.Len() == 0 && ev.Item.Text != "" {
				a.contentBuf.WriteString(ev.Item.Text)
			} else if ev.Item.Type == "mcpToolCall" && ev.Item.Name != "" {
				tr := ToolTraceItem{ToolName: ev.Item.Name, Summary: "MCP 工具调用", Status: "allowed"}
				a.outcome.ToolTraces = append(a.outcome.ToolTraces, tr)
				if a.sink != nil {
					a.sink.OnToolTrace(tr)
				}
			}
		}
	case msg.Method == "turn/completed":
		var ev struct {
			Turn struct{ ID, Status string } `json:"turn"`
		}
		_ = json.Unmarshal(msg.Params, &ev)
		if ev.Turn.Status == "interrupted" || ev.Turn.Status == "cancelled" {
			a.outcome.Interrupted = true
		}
		a.done = true
	}
	return nil
}

func parseCodexMcpToolEvent(method string, raw json.RawMessage) (ToolTraceItem, bool) {
	var ev struct {
		ToolName   string `json:"toolName"`
		Name       string `json:"name"`
		Summary    string `json:"summary"`
		Status     string `json:"status"`
		DurationMs int64  `json:"durationMs"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return ToolTraceItem{}, false
	}
	name := strings.TrimSpace(ev.ToolName)
	if name == "" {
		name = strings.TrimSpace(ev.Name)
	}
	if name == "" {
		return ToolTraceItem{}, false
	}
	st := ev.Status
	if st == "" {
		if strings.HasSuffix(method, "/started") {
			st = "running"
		} else {
			st = "allowed"
		}
	}
	return ToolTraceItem{
		ToolName:   name,
		Summary:    strings.TrimSpace(ev.Summary),
		Status:     st,
		DurationMs: ev.DurationMs,
	}, true
}
