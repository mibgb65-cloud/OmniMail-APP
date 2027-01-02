package omniagent

import (
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

func TestBackgroundSendRequiresResolvedTools(t *testing.T) {
	r := &Run{State: State{Background: true, Access: "write", Traces: []agentharness.ToolTraceItem{{ToolName: "send_draft", Status: "allowed"}}, Rounds: []ai.AgentResponse{{Calls: []ai.AgentCall{{Name: "send_draft", Result: "queued"}}}}}}
	if !r.canFinishSend() {
		t.Fatal("已完成的发信可以核对回执")
	}
	r.Rounds[0].Calls = append(r.Rounds[0].Calls, ai.AgentCall{Name: "get_message"})
	if r.canFinishSend() {
		t.Fatal("仍有未执行的工具")
	}
	r.Rounds[0].Calls = r.Rounds[0].Calls[:1]
	r.Traces[0].Status = "error"
	if r.canFinishSend() {
		t.Fatal("工具未执行成功")
	}
	r.Traces[0].Status = "allowed"
	r.PendingWrite = "send_draft"
	if r.canFinishSend() {
		t.Fatal("发送结果待核实")
	}
	r.PendingWrite = ""
	r.Background = false
	if r.canFinishSend() {
		t.Fatal("前台对话不可按后台任务收尾")
	}
}
