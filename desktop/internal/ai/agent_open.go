package ai

import "encoding/json"

type agentObject = map[string]any

func openAgentBody(model string, input AgentRequest) agentObject {
	user := agentObject{"role": "user", "content": input.User}
	if len(input.Images) > 0 {
		parts := []agentObject{{"type": "text", "text": input.User}}
		for _, image := range input.Images {
			parts = append(parts, agentObject{
				"type":      "image_url",
				"image_url": agentObject{"url": "data:" + image.MimeType + ";base64," + image.Data},
			})
		}
		user["content"] = parts
	}
	msgs := []agentObject{{"role": "system", "content": input.System}, user}
	for _, r := range input.Rounds {
		var calls []agentObject
		for _, c := range r.Calls {
			calls = append(calls, agentObject{"id": c.ID, "type": "function", "function": agentObject{"name": c.Name, "arguments": string(c.Args)}})
		}
		message := agentObject{"role": "assistant", "content": r.Text, "tool_calls": calls}
		if r.ReasoningContent != nil {
			message["reasoning_content"] = *r.ReasoningContent
		}
		msgs = append(msgs, message)
		for _, c := range r.Calls {
			msgs = append(msgs, agentObject{"role": "tool", "tool_call_id": c.ID, "content": c.Result})
		}
	}
	// 兼容服务可能完全不识别 stream 字段。需要流式回复时由 AgentStep 显式开启。
	body := agentObject{"model": model, "messages": msgs, "max_tokens": 4096}
	var tools []agentObject
	for _, t := range input.Tools {
		fn := agentObject{"name": t.Name, "description": t.Description, "parameters": t.Parameters}
		tools = append(tools, agentObject{"type": "function", "function": fn})
	}
	if len(tools) > 0 {
		body["tools"] = tools
	}
	return body
}

func parseOpenAgent(data []byte) (AgentResponse, error) {
	var response struct {
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct {
				Content   string
				Reasoning *string `json:"reasoning_content"`
				Calls     []struct {
					ID, Type string
					Function struct{ Name, Arguments string }
				} `json:"tool_calls"`
			}
		}
		Usage struct {
			Total int `json:"total_tokens"`
		}
	}
	if json.Unmarshal(data, &response) != nil || len(response.Choices) != 1 {
		return AgentResponse{}, ErrAgentProtocol
	}
	choice := response.Choices[0]
	out := AgentResponse{Text: choice.Message.Content, Tokens: response.Usage.Total}
	if len(choice.Message.Calls) == 0 && choice.Finish == "stop" {
		return out, nil
	}
	if choice.Finish != "tool_calls" || len(choice.Message.Calls) == 0 {
		return AgentResponse{}, ErrAgentProtocol
	}
	out.ReasoningContent = choice.Message.Reasoning
	for _, c := range choice.Message.Calls {
		if c.Type != "function" {
			return AgentResponse{}, ErrAgentProtocol
		}
		out.Calls = append(out.Calls, AgentCall{ID: c.ID, Name: c.Function.Name, Args: json.RawMessage(c.Function.Arguments)})
	}
	return out, nil
}
