package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAgentStreamOptionErrors(t *testing.T) {
	in := AgentRequest{OnText: func(string) error { return nil }, Tools: []AgentTool{{Name: "read"}}}
	for _, c := range []struct {
		message string
		want    error
	}{
		{`{"error":{"param":"stream","code":"unsupported_parameter"}}`, ErrUnsupportedStream},
		{`{"message":"This model does not support streaming"}`, ErrUnsupportedStream},
		{`Unknown parameter: 'stream'`, ErrUnsupportedStream},
		{`当前模型不支持流式回复`, ErrUnsupportedStream},
		{`Tools are not supported`, ErrUnsupportedTools},
		{`{"error":{"message":"Function calling is not supported in streaming mode"}}`, ErrUnsupportedStream},
		{`{"error":"Streaming is not supported"}`, ErrUnsupportedStream},
		{`{"error":{"param":"stream","message":"Not supported"}}`, ErrUnsupportedStream},
		{`{"error":{"param":"stream","message":"Expected a boolean"}}`, nil},
		{`{"error":{"param":"tools","message":"Unsupported parameter"}}`, ErrUnsupportedTools},
		{`Unknown parameter: 'tools.0.function.name'`, nil},
		{`工具调用不支持流式输出`, ErrUnsupportedStream},
		{`upstream not supported`, nil},
		{`Unsupported field: 'stream_options'`, nil},
		{`Unsupported tools_choice`, nil},
		{`temperature is not supported when streaming`, nil},
		{`{"error":{"param":"tools.0.description","code":"unsupported_parameter"}}`, nil},
	} {
		if got := rejectedAgentOption([]byte(c.message), in); got != c.want {
			t.Errorf("%s: got %v, want %v", c.message, got, c.want)
		}
	}
}

func TestNativeAgentProtocols(t *testing.T) {
	cases := []struct {
		name, reply, expected string
		parse                 func([]byte) (AgentResponse, error)
		build                 func(AgentRequest) agentObject
	}{
		{"compatible", `{"choices":[{"finish_reason":"tool_calls","message":{"tool_calls":[{"type":"function","id":"c1","function":{"name":"read","arguments":"{}"}}]}}]}`, `"tool_call_id":"c1"`, parseOpenAgent, func(in AgentRequest) agentObject { return openAgentBody("test", in) }},
		{"claude", `{"stop_reason":"tool_use","content":[{"id":"c1","type":"tool_use","name":"read","input":{}}]}`, `"tool_use_id":"c1"`, parseClaudeAgent, func(in AgentRequest) agentObject { return claudeAgentBody("test", in) }},
		{"gemini", `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"functionCall":{"id":"c1","name":"read","args":{}},"thoughtSignature":"sig"}]}}]}`, `"thoughtSignature":"sig"`, parseGeminiAgent, geminiAgentBody},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := tc.parse([]byte(tc.reply))
			if err != nil || len(r.Calls) != 1 || r.Calls[0].ID != "c1" {
				t.Fatal(r, err)
			}
			r.Calls[0].Result = "result-data"
			raw, err := json.Marshal(tc.build(AgentRequest{Rounds: []AgentResponse{r}}))
			if err != nil || !strings.Contains(string(raw), tc.expected) || !strings.Contains(string(raw), "result-data") || strings.Count(string(raw), `"c1"`) != 2 {
				t.Fatal(string(raw), err)
			}
			if _, err = tc.parse([]byte(tc.reply[:len(tc.reply)-1])); err == nil {
				t.Fatal("accepted truncated response")
			}
		})
	}
}
