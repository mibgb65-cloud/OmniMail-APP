package ai

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func streamFixture(provider string, parts []string, onText func(string) error) (AgentResponse, error) {
	body := ": keepalive\r\n\r\ndata: " + strings.Join(parts, "\r\n\r\ndata: ") + "\r\n\r\n"
	return readAgentResponse(context.Background(), strings.NewReader(body), provider, onText, nil)
}

func TestAgentStreamText(t *testing.T) {
	streams := map[string][]string{
		"custom": {
			`{"choices":[{"delta":{"role":"assistant","reasoning_content":"思考"}}]}`,
			`{"choices":[{"delta":{"content":"你好"}}]}`,
			`{"choices":[{"delta":{"content":"，世界"},"finish_reason":"stop"}]}`,
			`{"choices":[],"usage":{"total_tokens":12}}`, "[DONE]",
		},
		"claude": {
			`{"type":"message_start","message":{"usage":{"input_tokens":7}}}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"thinking"}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"思考"}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`,
			`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"你好"}}`,
			`{"type":"ping"}`,
			`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"，世界"}}`,
			`{"type":"content_block_stop","index":1}`,
			`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5}}`,
			`{"type":"message_stop"}`,
		},
		"gemini": {
			`{"candidates":[{"content":{"parts":[{"thought":true,"text":"思考"},{"text":"你好"}]}}]}`,
			`{"candidates":[{"content":{"parts":[{"text":"，世界"}]},"finishReason":"STOP"}],"usageMetadata":{"totalTokenCount":12}}`,
		},
	}
	for provider, parts := range streams {
		t.Run(provider, func(t *testing.T) {
			var seen []string
			resp, err := streamFixture(provider, parts, func(text string) error { seen = append(seen, text); return nil })
			if err != nil || resp.Text != "你好，世界" || resp.Tokens != 12 || !slices.Equal(seen, []string{"你好", "你好，世界"}) {
				t.Fatal(resp, seen, err)
			}
			_, err = streamFixture(provider, parts, func(string) error { return context.Canceled })
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if _, err = streamFixture(provider, parts[:1], nil); err == nil {
				t.Fatal("中断后误判为完成")
			}
		})
	}
}

func TestAgentStreamTools(t *testing.T) {
	streams := map[string][]string{
		"custom": {
			`{"choices":[{"delta":{"tool_calls":[{"index":1,"type":"function","id":"b","function":{"name":"next","arguments":"{"}},{"index":0,"type":"function","id":"a","function":{"name":"read","arguments":"{\"ref\":"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"M1\"}"}},{"index":1,"function":{"arguments":"}"}}]}}]}`,
			`{"choices":[{"finish_reason":"tool_calls","delta":{}}]}`, "[DONE]",
		},
		"claude": {
			`{"type":"message_start"}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"tool_use","name":"read","id":"a","input":{}}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"ref\":"}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"\"M1\"}"}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"content_block_start","index":1,"content_block":{"type":"tool_use","name":"next","id":"b","input":{}}}`,
			`{"type":"content_block_stop","index":1}`,
			`{"type":"message_delta","delta":{"stop_reason":"tool_use"}}`,
			`{"type":"message_stop"}`,
		},
		"gemini": {
			`{"candidates":[{"content":{"parts":[{"functionCall":{"name":"read","args":{"ref":"M1"}},"thoughtSignature":"opaque"}]}}]}`,
			`{"candidates":[{"content":{"parts":[{"functionCall":{"name":"next"}}]}}]}`,
			`{"candidates":[{"finishReason":"STOP"}]}`,
		},
	}
	for provider, parts := range streams {
		t.Run(provider, func(t *testing.T) {
			resp, err := streamFixture(provider, parts, func(string) error { t.Error("工具参数进入正文"); return nil })
			if err != nil || len(resp.Calls) != 2 {
				t.Fatal(err, resp)
			}
			a, b := resp.Calls[0], resp.Calls[1]
			if a.ID == b.ID || a.Name != "read" || string(a.Args) != `{"ref":"M1"}` || b.Name != "next" || string(b.Args) != "{}" {
				t.Fatal(a, b)
			}
			if provider == "gemini" && (a.Signature != "opaque" || a.NativeID != "") {
				t.Fatal(a)
			}
			for n := 1; n < len(parts); n++ {
				partial, err := streamFixture(provider, parts[:n], nil)
				if err == nil || len(partial.Calls) > 0 {
					t.Fatal("断流后不能执行", n, partial)
				}
			}
		})
	}
}

func TestAgentStreamRejectsInvalidEvents(t *testing.T) {
	for _, bad := range []struct{ provider, data string }{
		{"custom", `{"choices":[{"delta":{"content":"半句"},"finish_reason":"length"}]}`},
		{"custom", `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"a","function":{"name":"read","arguments":"{"}}]},"finish_reason":"tool_calls"}]}`},
		{"custom", `{"choices":[{"delta":{"content":"` + strings.Repeat("字", 32001) + `"}}]}`},
		{"custom", `{"error":{"message":"服务中断"}}`},
		{"claude", `{"type":"content_block_stop","index":0}`},
		{"gemini", `{"candidates":[{"finishReason":"SAFETY","content":{"parts":[{"text":"未知"}]}}]}`},
		{"gemini", `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"functionCall":{"name":"read","willContinue":true}}]}}]}`},
	} {
		if _, err := streamFixture(bad.provider, []string{bad.data, "[DONE]"}, nil); err == nil {
			t.Fatal(bad.provider)
		}
	}
}

func TestAgentStreamWireFraming(t *testing.T) {
	for _, sep := range []string{"\n", "\r\n", "\r"} {
		data := []string{
			"\ufeffdata: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}", "",
			": heartbeat", "event: message", `data: {"choices":[`,
			`data: {"delta":{"content":"🌏"},"finish_reason":"stop"}]}`, "", "data: [DONE]", "",
		}
		reader := iotest.OneByteReader(strings.NewReader(strings.Join(data, sep)))
		var seen []string
		res, err := readAgentResponse(t.Context(), reader, "custom", func(s string) error {
			seen = append(seen, s)
			return nil
		}, parseOpenAgent)
		if err != nil || res.Text != "你好🌏" || !slices.Equal(seen, []string{"你好", "你好🌏"}) {
			t.Errorf("separator %q: %v, %v", sep, seen, err)
		}
	}
	jsonBody := "\ufeff" + `{"choices":[{"message":{"content":"普通回复"},"finish_reason":"stop"}]}`
	res, err := readAgentResponse(t.Context(), strings.NewReader(jsonBody), "custom", nil, parseOpenAgent)
	if err != nil || res.Text != "普通回复" {
		t.Fatal(res, err)
	}
}

func TestAgentStreamNetworkError(t *testing.T) {
	for _, prefix := range []string{"", "data: {\"choices\":[{\"delta\":{\"content\":\"开始\"}}]}\n\n"} {
		body := io.MultiReader(strings.NewReader(prefix), iotest.ErrReader(context.DeadlineExceeded))
		_, err := readAgentResponse(t.Context(), body, "custom", nil, parseOpenAgent)
		var provider *ProviderError
		if !errors.As(err, &provider) || !strings.Contains(provider.Message, "超时") {
			t.Errorf("首段长度 %d，超时原因丢失 %v", len(prefix), err)
		}
	}
}
