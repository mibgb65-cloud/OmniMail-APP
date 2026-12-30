package ai

import (
	"encoding/json"
	"fmt"
)

func geminiAgentBody(in AgentRequest) agentObject {
	text := func(s string) []agentObject { return []agentObject{{"text": s}} }
	initial := text(in.User)
	for _, image := range in.Images {
		initial = append(initial, agentObject{"inlineData": agentObject{"mimeType": image.MimeType, "data": image.Data}})
	}
	contents := []agentObject{{"role": "user", "parts": initial}}
	for _, r := range in.Rounds {
		var parts, results []agentObject
		if r.Text != "" {
			parts = text(r.Text)
		}
		for _, c := range r.Calls {
			call := agentObject{"name": c.Name, "args": c.Args}
			result := agentObject{"name": c.Name, "response": agentObject{"result": c.Result}}
			if c.NativeID != "" {
				call["id"] = c.NativeID
				result["id"] = c.NativeID
			}
			part := agentObject{"functionCall": call}
			if c.Signature != "" {
				part["thoughtSignature"] = c.Signature
			}
			parts = append(parts, part)
			results = append(results, agentObject{"functionResponse": result})
		}
		contents = append(contents, agentObject{"role": "model", "parts": parts}, agentObject{"role": "user", "parts": results})
	}
	body := agentObject{"systemInstruction": agentObject{"parts": text(in.System)}, "contents": contents, "generationConfig": agentObject{"maxOutputTokens": 4096}}
	var tools []agentObject
	for _, t := range in.Tools {
		tools = append(tools, agentObject{"name": t.Name, "description": t.Description, "parametersJsonSchema": t.Parameters})
	}
	if len(tools) > 0 {
		body["tools"] = []agentObject{{"functionDeclarations": tools}}
	}
	return body
}

func parseGeminiAgent(raw []byte) (AgentResponse, error) {
	var stream agentStream
	if err := stream.geminiEvent(raw); err != nil || !stream.stopped {
		return AgentResponse{}, ErrAgentProtocol
	}
	stream.out.Text = stream.text.String()
	return stream.out, nil
}

func (s *agentStream) geminiEvent(raw []byte) error {
	var resp struct {
		Candidates []struct {
			Index        int
			FinishReason string
			Content      struct {
				Parts []struct {
					Text, ThoughtSignature string
					Thought                bool
					FunctionCall           *struct {
						ID, Name     string
						Args         json.RawMessage
						PartialArgs  json.RawMessage
						WillContinue bool
					}
				}
			}
		}
		UsageMetadata struct{ TotalTokenCount int }
	}
	if json.Unmarshal(raw, &resp) != nil {
		return ErrAgentProtocol
	}
	if tokens := resp.UsageMetadata.TotalTokenCount; tokens > 0 {
		s.out.Tokens = tokens
		if len(resp.Candidates) == 0 {
			return nil
		}
	}
	if s.stopped || len(resp.Candidates) != 1 || resp.Candidates[0].Index != 0 {
		return ErrAgentProtocol
	}
	candidate := resp.Candidates[0]
	if candidate.FinishReason != "" && candidate.FinishReason != "STOP" {
		return ErrAgentProtocol
	}
	for _, p := range candidate.Content.Parts {
		i := s.parts
		s.parts++
		if p.Thought {
			continue
		}
		if fn := p.FunctionCall; fn != nil {
			if fn.WillContinue || len(fn.PartialArgs) > 0 || p.Text != "" {
				return ErrAgentProtocol
			}
			id := fn.ID
			if id == "" {
				id = fmt.Sprintf("part-%d", i)
			}
			if len(fn.Args) == 0 {
				fn.Args = json.RawMessage("{}")
			}
			s.out.Calls = append(s.out.Calls, AgentCall{ID: id, NativeID: fn.ID, Name: fn.Name, Args: fn.Args, Signature: p.ThoughtSignature})
		} else if err := s.write(p.Text); err != nil {
			return err
		}
	}
	s.stopped = candidate.FinishReason == "STOP"
	return nil
}
