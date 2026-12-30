package agentharness

import (
	"context"
	"encoding/base64"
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
		"systemPrompt": BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt, req.AdvancedPermissions),
	}, true, &newRes, nil); err != nil || newRes.SessionID == "" {
		return "", ErrProtocolFailed
	}
	return applyModel(newRes.SessionID), nil
}

func handleAgyEnvelope(ctx context.Context, rpc *stdioRPC, msg rpcEnvelope, req TurnRequest, workDir string, contentBuf, reasonBuf *strings.Builder, outcome *TurnOutcome, sink EventSink) error {
	if msg.Method == "session/request_permission" && len(msg.ID) > 0 {
		optID, allowed, toolName, denyMsg := resolveAgyPermissionOption(ctx, sink, msg.Params, req.ProfileDir, workDir, req.AdvancedPermissions)
		_ = rpc.respondResult(msg.ID, map[string]any{
			"outcome": map[string]string{"outcome": "selected", "optionId": optID},
		})
		if !allowed {
			if denyMsg == "" {
				denyMsg = "已拒绝未经授权的文件修改或命令请求"
			}
			tr := ToolTraceItem{ToolName: toolName, Summary: denyMsg, Status: "denied"}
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
			Delta      string `json:"delta"`
			Text       string `json:"text"`
			Title      string `json:"title"`
			ToolName   string `json:"toolName"`
			Status     string `json:"status"`
			ToolCallID string `json:"toolCallId"`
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
		name := normalizeAgyToolName(u.ToolName, u.Title)
		if name != "" {
			st := u.Status
			if st == "pending" || st == "in_progress" {
				st = "running"
			} else if st == "" || st == "completed" {
				st = "allowed"
			}
			tr := ToolTraceItem{CallID: u.ToolCallID, ToolName: name, Summary: strings.TrimSpace(u.Title), Status: st}
			outcome.ToolTraces = append(outcome.ToolTraces, tr)
			if sink != nil {
				sink.OnToolTrace(tr)
			}
		}
	}
}

func normalizeAgyToolName(toolName, title string) string {
	raw := strings.TrimSpace(toolName)
	if raw == "" {
		raw = strings.TrimSpace(title)
	}
	trimmed := strings.TrimSpace(strings.TrimPrefix(raw, "Run "))
	for _, pfx := range []string{"mcp__omnimail__", "mcp_omnimail_"} {
		if strings.HasPrefix(trimmed, pfx) {
			return "mcp__omnimail__" + strings.TrimPrefix(trimmed, pfx)
		}
	}
	return raw
}

func agyPromptBlocks(prompt string, images []ImageAttachment) ([]map[string]string, error) {
	blocks := []map[string]string{{"type": "text", "text": prompt}}
	for _, image := range images {
		switch image.MimeType {
		case "image/png", "image/jpeg", "image/gif", "image/webp":
		default:
			return nil, ErrProtocolFailed
		}
		if len(image.Data) == 0 || len(image.Data) > 8<<20 {
			return nil, ErrProtocolFailed
		}
		blocks = append(blocks, map[string]string{
			"type": "image", "mimeType": image.MimeType,
			"data": base64.StdEncoding.EncodeToString(image.Data),
		})
	}
	return blocks, nil
}
