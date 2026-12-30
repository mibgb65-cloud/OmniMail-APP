package ai

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestAgentEffortPayload(t *testing.T) {
	for _, tc := range []struct{ provider, level, field string }{
		{"openai", "medium", `"reasoning_effort":"medium"`},
		{"custom", "high", `"reasoning_effort":"high"`},
		{"custom", "focused-v2", `"reasoning_effort":"focused-v2"`},
		{"deepseek", "max", `"reasoning_effort":"max"`},
		{"deepseek", "none", `"reasoning_effort":"none"`},
		{"gemini", "low", `"thinkingConfig":{"thinkingLevel":"LOW"}`},
		{"claude", "high", `"output_config":{"effort":"high"}`},
	} {
		t.Run(tc.provider+"-"+tc.level, func(t *testing.T) {
			var in AgentRequest
			body := openAgentBody("model", in)
			switch tc.provider {
			case "gemini":
				body = geminiAgentBody(in)
			case "claude":
				body = claudeAgentBody("model", in)
			}
			before, _ := json.Marshal(body)
			if err := setAgentEffort(tc.provider, "", body); err != nil {
				t.Fatal(err)
			}
			after, _ := json.Marshal(body)
			if !slices.Equal(before, after) {
				t.Fatal("默认档位改变了原请求")
			}
			if err := setAgentEffort(tc.provider, tc.level, body); err != nil {
				t.Fatal(err)
			}
			encoded, _ := json.Marshal(body)
			if !strings.Contains(string(encoded), tc.field) {
				t.Fatal("缺少协议对应的思考强度字段")
			}
			if tc.provider == "openai" && (body["max_tokens"] != nil || body["max_completion_tokens"] != 4096) {
				t.Fatal("推理模型的输出限制设置错误")
			}
		})
	}
	if setAgentEffort("custom", "bad value", agentObject{}) == nil {
		t.Fatal("接受了无效标识符")
	}
}
