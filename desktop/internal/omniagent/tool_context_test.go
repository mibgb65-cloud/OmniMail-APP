package omniagent

import (
	"encoding/json"
	"strings"
	"testing"

	"omnimail/internal/ai"
)

func TestToolContextRetainsLatestEvidenceAndUserAnswer(t *testing.T) {
	rounds := []ai.AgentResponse{{Calls: []ai.AgentCall{{Name: "request_input", Result: "改在周三下午"}}}}
	for range 110 {
		rounds = append(rounds, ai.AgentResponse{Calls: []ai.AgentCall{{Name: "read_selected_mail", Result: "M1 · " + strings.Repeat("内容", 1800)}}})
	}
	rounds = append(rounds, ai.AgentResponse{Calls: []ai.AgentCall{{Name: "read_selected_mail", Result: "M2 · 最新确认"}}})
	for _, fresh := range []bool{true, false} {
		native, notes := toolContext(rounds, fresh)
		encoded, err := json.Marshal([]any{native, notes})
		if err != nil || len(encoded) > 320<<10 || !strings.Contains(string(encoded), "改在周三下午") || !strings.Contains(string(encoded), "M2 · 最新确认") || !strings.Contains(string(encoded), "早期工具结果已节选") {
			t.Fatal(fresh, err, len(encoded))
		}
		if fresh != (len(native) == 0) || len(rounds[1].Calls[0].Result) < 10000 {
			t.Fatal("原生回填或原始记录被破坏")
		}
	}
}
