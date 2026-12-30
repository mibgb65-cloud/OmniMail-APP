package ai

import "encoding/json"

func claudeAgentBody(model string, in AgentRequest) agentObject {
	var content any = in.User
	if len(in.Images) > 0 {
		parts := []agentObject{{"type": "text", "text": in.User}}
		for _, image := range in.Images {
			parts = append(parts, agentObject{
				"type":   "image",
				"source": agentObject{"type": "base64", "media_type": image.MimeType, "data": image.Data},
			})
		}
		content = parts
	}
	msgs := []agentObject{{"role": "user", "content": content}}
	for _, r := range in.Rounds {
		var parts, results []agentObject
		if r.Text != "" {
			parts = append(parts, agentObject{"type": "text", "text": r.Text})
		}
		for _, c := range r.Calls {
			parts = append(parts, agentObject{"type": "tool_use", "id": c.ID, "name": c.Name, "input": c.Args})
			results = append(results, agentObject{"type": "tool_result", "tool_use_id": c.ID, "content": c.Result})
		}
		msgs = append(msgs, agentObject{"role": "assistant", "content": parts}, agentObject{"role": "user", "content": results})
	}
	body := agentObject{"model": model, "system": in.System, "messages": msgs, "max_tokens": 4096}
	var tools []agentObject
	for _, t := range in.Tools {
		tools = append(tools, agentObject{"name": t.Name, "description": t.Description, "input_schema": t.Parameters})
	}
	if len(tools) > 0 {
		body["tools"] = tools
	}
	return body
}

func parseClaudeAgent(raw []byte) (AgentResponse, error) {
	var data struct {
		Stop    string `json:"stop_reason"`
		Content []struct {
			Type, Text, Name, ID string
			Input                json.RawMessage
		}
		Usage struct {
			Input  int `json:"input_tokens"`
			Output int `json:"output_tokens"`
		}
	}
	if json.Unmarshal(raw, &data) != nil {
		return AgentResponse{}, ErrAgentProtocol
	}
	out := AgentResponse{Tokens: data.Usage.Input + data.Usage.Output}
	for _, p := range data.Content {
		switch p.Type {
		case "text":
			out.Text += p.Text
		case "tool_use":
			out.Calls = append(out.Calls, AgentCall{ID: p.ID, Name: p.Name, Args: p.Input})
		}
	}
	if (len(out.Calls) > 0 && data.Stop != "tool_use") || (len(out.Calls) == 0 && data.Stop != "end_turn") {
		return AgentResponse{}, ErrAgentProtocol
	}
	return out, nil
}
