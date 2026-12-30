package omniagent

import (
	"fmt"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

func TestPartialSubjectRefs(t *testing.T) {
	prior := &Run{Progress: agentharness.OmniProgress{Sources: []agentharness.OmniSource{
		{Ref: "S1", Kind: "mail", ID: "one", Label: "十月考勤统计"},
		{Ref: "S2", Kind: "mail", ID: "two", Label: "报销通知"},
		{Ref: "S3", Kind: "mail", ID: "three", Label: "月度报表"},
	}}}
	cited := map[string]bool{"S1": true, "S2": true, "S3": true}
	for _, tc := range []struct {
		prompt string
		refs   []string
	}{
		{"跳转考勤", []string{"S1"}},
		{"打开报销通知", []string{"S2"}},
		{"打开月度报表", []string{"S3"}},
		{"打开邮件", nil},
	} {
		got := prior.partialSubjectRefs(cited, tc.prompt)
		if len(got) != len(tc.refs) {
			t.Fatalf("%q => %v", tc.prompt, got)
		}
		for _, ref := range tc.refs {
			if !got[ref] {
				t.Fatalf("%q => %v", tc.prompt, got)
			}
		}
	}
	prior.Progress.Sources = append(prior.Progress.Sources, agentharness.OmniSource{Ref: "S4", Kind: "mail", ID: "four", Label: "考勤补卡"})
	cited["S4"] = true
	if refs := prior.partialSubjectRefs(cited, "跳转考勤"); len(refs) != 2 || !refs["S1"] || !refs["S4"] {
		t.Fatalf("多封主题部分命中应保留候选: %v", refs)
	}
	settings := &Run{Progress: agentharness.OmniProgress{Sources: []agentharness.OmniSource{
		{Ref: "S1", Kind: "mail", ID: "one", Label: "系统设置提醒"},
	}}}
	if refs := settings.partialSubjectRefs(map[string]bool{"S1": true}, "打开设置"); len(refs) != 0 {
		t.Fatalf("通用界面词不应命中主题: %v", refs)
	}
	if refs := settings.partialSubjectRefs(map[string]bool{"S1": true}, "打开系统设置提醒"); len(refs) != 1 {
		t.Fatalf("主题完整短语仍应命中: %v", refs)
	}
	if !asksTopicGroup("总结第一封") || !asksTopicGroup("总结这几封") || !asksTopicGroup("对比这两封") || !asksTopicGroup("总结第1封") ||
		asksTopicGroup("跳转考勤") || asksTopicGroup("总结考勤") || asksTopicGroup("请第一时间回复这封邮件") {
		t.Fatal("整组或序数追问判断有误")
	}
}

func TestRecentFocusGroupFollowup(t *testing.T) {
	sources := []agentharness.OmniSource{
		{Ref: "S1", Kind: "mail", ID: "m1", Read: true},
		{Ref: "S2", Kind: "mail", ID: "m2", Read: true},
	}
	prior := &Run{State: State{
		OpenedRef: "S1",
		Followup:  &mailFollowup{Single: new(true), Focus: []string{"S1"}},
		Progress:  agentharness.OmniProgress{Sources: sources},
	}}
	if got := prior.recentFocusFor(map[string]bool{"S1": true}, "总结这几封"); len(got) != 0 {
		t.Fatalf("整组追问不应只保留已打开的单封: %v", got)
	}
	if got := prior.recentFocusFor(map[string]bool{"S1": true, "S2": true}, "总结这几封"); len(got) != 2 {
		t.Fatalf("整组追问应沿用多封引用: %v", got)
	}
	if got := prior.recentFocusFor(nil, "总结考勤"); len(got) != 1 || !got["S1"] {
		t.Fatalf("普通追问仍应定位已打开邮件: %v", got)
	}
}

func TestRecentFocusCapsBroadAutoCitation(t *testing.T) {
	sources := make([]agentharness.OmniSource, 0, 9)
	cited := map[string]bool{}
	for i := 1; i <= 9; i++ {
		ref := fmt.Sprintf("S%d", i)
		sources = append(sources, agentharness.OmniSource{Ref: ref, Kind: "mail", ID: fmt.Sprintf("m%d", i), Read: true})
		cited[ref] = true
	}
	prior := &Run{Progress: agentharness.OmniProgress{Sources: sources}}
	if got := prior.recentFocus(cited); len(got) != 0 {
		t.Fatalf("大量引用不应自动全部优先核对: %v", got)
	}
	if got := prior.recentFocus(map[string]bool{"S1": true, "S2": true}); len(got) != 2 {
		t.Fatalf("少量引用应保留焦点: %v", got)
	}
	prior.Followup = &mailFollowup{Single: new(true), Focus: []string{"S1"}}
	if got := prior.recentFocus(cited); len(got) != 1 || !got["S1"] {
		t.Fatalf("已确认单封焦点不应被引用数量上限清掉: %v", got)
	}
}

func TestCallKeyCanonicalNavigateRef(t *testing.T) {
	r := &Run{Extra: []Source{{Kind: "mail", ID: "mail-1", Account: "a"}}}
	byRef := ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail","mailId":"S1"}`)}
	byID := ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"mailId":"mail-1","route":"mail"}`)}
	other := ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail","mailId":"mail-2"}`)}
	noisy := ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"MAIL","mailId":"s1","folder":"starred","searchQuery":"ignored"}`)}
	if r.callKey(byRef) != r.callKey(byID) || r.callKey(byRef) != r.callKey(noisy) {
		t.Fatal("同一跳转目标的不同编号或无关字段应视为相同操作")
	}
	if r.callKey(byRef) == r.callKey(other) {
		t.Fatal("不同跳转目标不应合并")
	}
	draftRef := ai.AgentCall{Name: "create_draft", Args: []byte(`{"mode":"reply","replyToMailId":"S1","body":"hi"}`)}
	draftID := ai.AgentCall{Name: "create_draft", Args: []byte(`{"mode":"reply","replyToMailId":"mail-1","body":"hi"}`)}
	if r.callKey(draftRef) != r.callKey(draftID) {
		t.Fatal("写入目标编号别名应归一化后去重")
	}
	readRef := ai.AgentCall{Name: "get_message", Args: []byte(`{"mailId":"S1"}`)}
	readID := ai.AgentCall{Name: "get_message", Args: []byte(`{"mailId":"mail-1"}`)}
	if r.callKey(readRef) != r.callKey(readID) {
		t.Fatal("读信目标编号别名应归一化")
	}
	round := func(call ai.AgentCall) ai.AgentResponse {
		call.Result = "已打开"
		return ai.AgentResponse{Calls: []ai.AgentCall{call}}
	}
	r.Rounds = []ai.AgentResponse{round(byRef), round(byID)}
	if !repeated(r, round(byRef)) {
		t.Fatal("编号与真实 ID 交替跳转同一目标应判定重复")
	}
}
