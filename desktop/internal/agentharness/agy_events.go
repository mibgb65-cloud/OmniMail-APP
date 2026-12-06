package agentharness

import (
	"encoding/json"
	"strings"
)

func agyEnsureSession(rpc *stdioRPC, req TurnRequest, cwd string) (string, error) {
	mcpList := []map[string]any{{
		"name":      "omnimail",
		"transport": "http",
		"url":       req.McpEndpointURL,
		"headers":   map[string]string{"Authorization": "Bearer " + req.McpBearerToken},
	}}
	applyModel := func(sid string) string {
		if m := strings.TrimSpace(req.Model); m != "" && sid != "" {
			_ = rpc.call("session/set_model", map[string]any{"sessionId": sid, "modelId": m}, true, nil, nil)
		}
		return sid
	}
	sessionID := strings.TrimSpace(req.RemoteSessionID)
	if sessionID != "" {
		var loadRes struct {
			SessionID string `json:"sessionId"`
		}
		if err := rpc.call("session/load", map[string]any{
			"sessionId": sessionID, "cwd": cwd, "mcpServers": mcpList,
		}, true, &loadRes, nil); err == nil {
			if loadRes.SessionID != "" {
				return applyModel(loadRes.SessionID), nil
			}
			return applyModel(sessionID), nil
		}
	}
	var newRes struct {
		SessionID string `json:"sessionId"`
	}
	if err := rpc.call("session/new", map[string]any{
		"cwd":          cwd,
		"mcpServers":   mcpList,
		"systemPrompt": BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt),
	}, true, &newRes, nil); err != nil || newRes.SessionID == "" {
		return "", ErrProtocolFailed
	}
	return applyModel(newRes.SessionID), nil
}

func handleAgyEnvelope(rpc *stdioRPC, msg rpcEnvelope, contentBuf, reasonBuf *strings.Builder, outcome *TurnOutcome, sink EventSink) error {
	if msg.Method == "session/request_permission" && len(msg.ID) > 0 {
		optID, allowed := isAllowedOmnimailPermission(msg.Params)
		_ = rpc.respondResult(msg.ID, map[string]any{
			"outcome": map[string]string{"outcome": "selected", "optionId": optID},
		})
		if !allowed {
			tr := ToolTraceItem{ToolName: "permission_guard", Summary: "已拒绝非 omnimail 原生写盘/命令请求", Status: "denied"}
			outcome.ToolTraces = append(outcome.ToolTraces, tr)
			if sink != nil {
				sink.OnToolTrace(tr)
			}
		}
		return nil
	}
	if len(msg.ID) > 0 && msg.Method != "" {
		_ = rpc.respondError(msg.ID, -32601, "method denied in OmniMail sandbox")
		return nil
	}
	if msg.Method == "session/update" {
		handleAgySessionUpdate(msg.Params, contentBuf, reasonBuf, outcome, sink)
	}
	return nil
}

func handleAgySessionUpdate(raw json.RawMessage, contentBuf, reasonBuf *strings.Builder, outcome *TurnOutcome, sink EventSink) {
	var env struct {
		Update struct {
			SessionUpdate string `json:"sessionUpdate"`
			Content       struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			Delta    string `json:"delta"`
			Text     string `json:"text"`
			Title    string `json:"title"`
			ToolName string `json:"toolName"`
			Status   string `json:"status"`
		} `json:"update"`
	}
	if json.Unmarshal(raw, &env) != nil {
		return
	}
	u := env.Update
	chunk := u.Content.Text
	if chunk == "" {
		chunk = u.Delta
	}
	if chunk == "" {
		chunk = u.Text
	}
	switch u.SessionUpdate {
	case "agent_message_chunk", "text_delta":
		if chunk != "" {
			contentBuf.WriteString(chunk)
			if sink != nil {
				sink.OnTextDelta(chunk)
			}
		}
	case "agent_thought_chunk", "thought_delta", "reasoning":
		if chunk != "" {
			reasonBuf.WriteString(chunk)
			if sink != nil {
				sink.OnReasoningDelta(chunk)
			}
		}
	case "tool_call", "tool_call_update":
		name := strings.TrimSpace(u.ToolName)
		if name == "" {
			name = strings.TrimSpace(u.Title)
		}
		if name != "" {
			st := u.Status
			if st == "" || st == "completed" {
				st = "allowed"
			}
			tr := ToolTraceItem{ToolName: name, Summary: strings.TrimSpace(u.Title), Status: st}
			outcome.ToolTraces = append(outcome.ToolTraces, tr)
			if sink != nil {
				sink.OnToolTrace(tr)
			}
		}
	}
}
