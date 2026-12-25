package ai

import "encoding/json"

type claudeStreamEvent struct {
	Type    string
	Index   *int
	Message struct {
		Usage struct {
			Input int `json:"input_tokens"`
		}
	}
	ContentBlock struct {
		Type, Text, Name, ID string
		Input                json.RawMessage
	} `json:"content_block"`
	Delta struct {
		Type, Text string
		JSON       string `json:"partial_json"`
		Stop       string `json:"stop_reason"`
	}
	Usage struct {
		Output int `json:"output_tokens"`
	}
}

func (s *agentStream) claudeEvent(raw []byte) error {
	var event claudeStreamEvent
	if json.Unmarshal(raw, &event) != nil {
		return ErrAgentProtocol
	}
	if event.Type == "ping" {
		return nil
	}
	if event.Type == "message_start" && !s.started {
		s.started = true
		s.out.Tokens = event.Message.Usage.Input
		return nil
	}
	if !s.started {
		return ErrAgentProtocol
	}
	if event.Type == "message_stop" && s.stopped {
		s.done = true
		return nil
	}
	if s.stopped {
		return ErrAgentProtocol
	}
	if event.Type == "message_delta" {
		want := "end_turn"
		if len(s.out.Calls) > 0 {
			want = "tool_use"
		}
		if s.block != "" || event.Delta.Stop != want {
			return ErrAgentProtocol
		}
		s.out.Tokens += event.Usage.Output
		s.stopped = true
		return nil
	}
	if event.Index == nil || *event.Index != s.parts {
		return ErrAgentProtocol
	}
	switch event.Type {
	case "content_block_start":
		if s.block != "" {
			return ErrAgentProtocol
		}
		p := event.ContentBlock
		s.block = p.Type
		switch s.block {
		case "text":
			return s.write(p.Text)
		case "tool_use":
			s.out.Calls = append(s.out.Calls, AgentCall{ID: p.ID, Name: p.Name, Args: p.Input})
		case "thinking", "redacted_thinking":
		default:
			return ErrAgentProtocol
		}
	case "content_block_delta":
		d := event.Delta
		switch {
		case s.block == "text" && d.Type == "text_delta":
			return s.write(d.Text)
		case s.block == "tool_use" && d.Type == "input_json_delta":
			if s.args.Len()+len(d.JSON) > 32000 {
				return ErrAgentProtocol
			}
			s.args.WriteString(d.JSON)
		case s.block == "thinking" && (d.Type == "thinking_delta" || d.Type == "signature_delta"):
		default:
			return ErrAgentProtocol
		}
	case "content_block_stop":
		if s.block == "" {
			return ErrAgentProtocol
		}
		if s.block == "tool_use" {
			c := &s.out.Calls[len(s.out.Calls)-1]
			if s.args.Len() > 0 {
				if len(c.Args) > 0 && string(c.Args) != "{}" {
					return ErrAgentProtocol
				}
				c.Args = json.RawMessage(s.args.String())
				s.args.Reset()
			}
			if !json.Valid(c.Args) {
				return ErrAgentProtocol
			}
		}
		s.parts++
		s.block = ""
	default:
		return ErrAgentProtocol
	}
	return nil
}
