package omniagent

import (
	"encoding/json"
	"strings"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

func TestCallFeedbackUsesDeclaredTools(t *testing.T) {
	r := &Run{workspaceTools: map[string]workspaceTool{}}
	tests := []struct{ name, args, tool, hint string }{
		{"search_messages", `{"query":""}`, "search_messages", "search_mailbox"},
		{"search_messages", `{"query":"x","arbitrary-secret":"do not echo"}`, "search_messages", "parameters"},
		{"untrusted-secret-tool", `{"secret":"do not echo"}`, "", "本次任务未开放"},
	}
	for _, tc := range tests {
		result := ai.AgentResponse{Calls: []ai.AgentCall{{ID: "test", Name: tc.name, Args: json.RawMessage(tc.args)}}}
		r.sanitizeCalls(&result)
		c := result.Calls[0]
		feedback := r.callFeedback(c)
		persisted, _ := json.Marshal(c)
		if c.Name != "invalid_call" || c.RejectedTool != tc.tool || !strings.Contains(feedback, tc.hint) {
			t.Fatalf("缺少纠错指引 %+v", c)
		}
		for _, text := range []string{feedback, string(persisted)} {
			if strings.Contains(text, "secret") || strings.Contains(text, "do not echo") {
				t.Error("无效输入进入纠错或检查点")
			}
		}
	}
}

func TestReadSelectedRejectsSRefWithHint(t *testing.T) {
	r := &Run{
		State: State{
			Sources:  []Source{{Kind: "mail", ID: "one", Account: "a"}},
			Extra:    []Source{{Kind: "mail", ID: "one", Account: "a"}},
			Progress: agentharness.OmniProgress{Sources: []agentharness.OmniSource{{Ref: "M1", Kind: "mail", ID: "one"}}},
		},
		workspaceTools: map[string]workspaceTool{},
	}
	result := ai.AgentResponse{Calls: []ai.AgentCall{{ID: "call", Name: "read_selected_mail", Args: json.RawMessage(`{"ref":"s1","offset":0}`)}}}
	r.sanitizeCalls(&result)
	c := result.Calls[0]
	feedback := r.callFeedback(c)
	if c.Name != "invalid_call" || c.RejectedTool != "read_selected_mail" || !strings.Contains(feedback, "get_message") || !strings.Contains(feedback, "M 编号") {
		t.Fatalf("S 编号应被专用纠错拒绝: %+v %s", c, feedback)
	}
	lower := ai.AgentResponse{Calls: []ai.AgentCall{{ID: "call", Name: "read_selected_mail", Args: json.RawMessage(`{"ref":"m1","offset":0}`)}}}
	r.sanitizeCalls(&lower)
	if lower.Calls[0].Name != "read_selected_mail" {
		t.Fatalf("小写 M 编号应归一后通过: %+v", lower.Calls[0])
	}
	rawID := ai.AgentResponse{Calls: []ai.AgentCall{{ID: "call", Name: "read_selected_mail", Args: json.RawMessage(`{"ref":"one","offset":0}`)}}}
	r.sanitizeCalls(&rawID)
	if rawID.Calls[0].Name != "invalid_call" || !strings.Contains(r.callFeedback(rawID.Calls[0]), "get_message") {
		t.Fatalf("真实邮件 ID 应改用 get_message: %+v", rawID.Calls[0])
	}
}

func TestConsecutiveInvalidCallsStopWithoutProgress(t *testing.T) {
	r := &Run{State: State{Rounds: []ai.AgentResponse{
		{Calls: []ai.AgentCall{{ID: "denied-one.1", Name: "invalid_call", Args: json.RawMessage(`{}`), Result: "bad-one"}}},
		{Calls: []ai.AgentCall{{ID: "denied-two.2", Name: "invalid_call", Args: json.RawMessage(`{}`), Result: "bad-two"}}},
	}}}
	next := ai.AgentResponse{Calls: []ai.AgentCall{{ID: "denied-three.3", Name: "invalid_call", Args: json.RawMessage(`{}`)}}}
	if !repeated(r, next) {
		t.Error("改变无效参数后仍在循环尝试")
	}
	r.Rounds[1].Calls[0] = ai.AgentCall{Name: "list_accounts", Result: "done"}
	if repeated(r, next) {
		t.Error("正常的工具进展应允许继续纠错")
	}
}
