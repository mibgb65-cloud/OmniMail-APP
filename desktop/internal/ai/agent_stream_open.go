package ai

import (
	"encoding/json"
	"strings"
)

type openCall struct {
	id, name string
	args     strings.Builder
}

type openFragment struct {
	Index    *int
	ID, Type string
	Function struct{ Name, Arguments string }
}

// 并行调用的参数可以交错到达。索引只用于配对，最终仍需独立校验调用编号与参数。
func (s *agentStream) addOpenCall(c openFragment) error {
	if c.Index == nil || *c.Index < 0 || (c.Type != "" && c.Type != "function") {
		return ErrAgentProtocol
	}
	if s.openCalls == nil {
		s.openCalls = map[int]*openCall{}
	}
	call := s.openCalls[*c.Index]
	if call == nil {
		call = &openCall{}
		s.openCalls[*c.Index] = call
	}
	if c.ID != "" {
		if call.id != "" && call.id != c.ID {
			return ErrAgentProtocol
		}
		call.id = c.ID
	}
	if c.Function.Name != "" {
		if call.name != "" && call.name != c.Function.Name {
			return ErrAgentProtocol
		}
		call.name = c.Function.Name
	}
	if call.args.Len()+len(c.Function.Arguments) > 32000 {
		return ErrAgentProtocol
	}
	call.args.WriteString(c.Function.Arguments)
	return nil
}

func (s *agentStream) openEvent(raw []byte) error {
	if string(raw) == "[DONE]" {
		if !s.stopped && (len(s.openCalls) > 0 || s.text.Len() == 0) {
			return ErrAgentProtocol
		}
		s.done = true
		return nil
	}
	var chunk struct {
		Choices []struct {
			Index int
			Delta struct {
				Content   string
				Reasoning *string         `json:"reasoning_content"`
				Tools     []openFragment  `json:"tool_calls"`
				Function  json.RawMessage `json:"function_call"`
			}
			Reason string `json:"finish_reason"`
		}
		Usage struct {
			Total int `json:"total_tokens"`
		}
	}
	if json.Unmarshal(raw, &chunk) != nil {
		return ErrAgentProtocol
	}
	if chunk.Usage.Total > 0 {
		s.out.Tokens = chunk.Usage.Total
	}
	if len(chunk.Choices) == 0 && chunk.Usage.Total > 0 {
		return nil
	}
	if s.stopped || len(chunk.Choices) != 1 {
		return ErrAgentProtocol
	}
	c := chunk.Choices[0]
	if c.Index != 0 || (len(c.Delta.Function) > 0 && string(c.Delta.Function) != "null") {
		return ErrAgentProtocol
	}
	if c.Delta.Reasoning != nil {
		if s.reasoning == nil {
			s.reasoning = new(strings.Builder)
		}
		s.reasoning.WriteString(*c.Delta.Reasoning)
	}
	for _, fragment := range c.Delta.Tools {
		if err := s.addOpenCall(fragment); err != nil {
			return err
		}
	}
	if err := s.write(c.Delta.Content); err != nil {
		return err
	}
	if c.Reason == "" {
		return nil
	}
	if (len(s.openCalls) > 0 && c.Reason != "tool_calls") || (len(s.openCalls) == 0 && c.Reason != "stop") {
		return ErrAgentProtocol
	}
	for i := range len(s.openCalls) {
		call := s.openCalls[i]
		if call == nil || call.id == "" || call.name == "" || !json.Valid([]byte(call.args.String())) {
			return ErrAgentProtocol
		}
		s.out.Calls = append(s.out.Calls, AgentCall{ID: call.id, Name: call.name, Args: json.RawMessage(call.args.String())})
	}
	if len(s.out.Calls) > 0 && s.reasoning != nil {
		value := s.reasoning.String()
		s.out.ReasoningContent = &value
	}
	s.stopped = true
	return nil
}
