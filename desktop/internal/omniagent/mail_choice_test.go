package omniagent

import (
	"context"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/profilemgr"
)

func TestConflictingMailTargetGuard(t *testing.T) {
	r := &Run{Prompt: "处理这封邮件", State: State{
		Followup: &mailFollowup{Single: new(true), Focus: []string{"S1"}},
		Extra:    []Source{{Kind: "mail", ID: "one"}, {Kind: "mail", ID: "two"}},
		Progress: agentharness.OmniProgress{Sources: []agentharness.OmniSource{
			{Ref: "S1", Kind: "mail", ID: "one"},
			{Ref: "S2", Kind: "mail", ID: "two"},
		}},
	}}
	r.workspaceTools = map[string]workspaceTool{"get_message": {name: "get_message", readOnly: true}}
	cases := []struct {
		prompt string
		call   ai.AgentCall
		want   bool
	}{
		{"处理这封邮件", ai.AgentCall{Name: "update_messages", Args: []byte(`{"mailIds":["S2"],"starred":true}`)}, true},
		{"处理这封邮件", ai.AgentCall{Name: "update_messages", Args: []byte(`{"mailIds":["S1"],"starred":true}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "reply_preview", Args: []byte(`{"ref":"S2","body":"x"}`)}, true},
		{"处理这封邮件", ai.AgentCall{Name: "get_message", Args: []byte(`{"mailId":"S2"}`)}, true},
		{"处理这封邮件", ai.AgentCall{Name: "get_message", Args: []byte(`{"mailId":"S1"}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "read_thread", Args: []byte(`{"id":"S2"}`)}, true},
		{"处理这封邮件", ai.AgentCall{Name: "read_thread", Args: []byte(`{"id":"S1"}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "get_thread", Args: []byte(`{"ref":"S2"}`)}, true},
		{"处理这封邮件", ai.AgentCall{Name: "find_free_slots", Args: []byte(`{"ref":"M1"}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "create_draft", Args: []byte(`{"mode":"new","replyToMailId":"S2","body":"x"}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "create_draft", Args: []byte(`{"mode":"reply","replyToMailId":"S2","body":"x"}`)}, true},
		{"处理这封邮件", ai.AgentCall{Name: "ui_open_compose_prefill", Args: []byte(`{"mode":"new","replyToMailId":"S2","body":"x"}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "ui_open_compose_prefill", Args: []byte(`{"draftId":"d1","replyToMailId":"S2","body":"x"}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "ui_open_compose_prefill", Args: []byte(`{"mode":"reply","replyToMailId":"S2","body":"x"}`)}, true},
		{"处理这封邮件", ai.AgentCall{Name: "read_selected_mail", Args: []byte(`{"ref":"M1","offset":0}`)}, false},
		{"处理这封邮件", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail","mailId":"S2"}`)}, true},
		{"回到收件箱", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail","folder":"inbox"}`)}, false},
		{"回到垃圾箱", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail"}`)}, false},
		{"back to inbox", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail"}`)}, false},
		{"回到收件箱", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail"}`)}, false},
		{"搜索邮件", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail","searchQuery":"x"}`)}, false},
		{"打开日历", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"calendar","mailId":"S2"}`)}, false},
		{"跳转", ai.AgentCall{Name: "ui_navigate", Args: []byte(`{"route":"mail","folder":"inbox"}`)}, true},
	}
	for _, tc := range cases {
		r.Prompt = tc.prompt
		if got := (Runtime{}).conflictingMailTarget(r, []ai.AgentCall{tc.call}); got != tc.want {
			t.Errorf("%s %s => %v, want %v", tc.call.Name, tc.call.Args, got, tc.want)
		}
	}
	reads, sess := &WorkspaceReads{}, &profilemgr.Session{Ctx: context.Background()}
	r.ID, r.Prompt = "run", "处理这封邮件"
	reads.putKey(sess, r.ID, "omni-threadId-other", "two")
	rt := Runtime{Session: sess, WorkspaceReads: reads}
	if !rt.conflictingMailTarget(r, []ai.AgentCall{{Name: "read_thread", Args: []byte(`{"id":"omni-threadId-other"}`)}}) {
		t.Error("往来代号指向其他邮件时应拦截")
	}
	reads.putKey(sess, r.ID, "omni-threadId-same", "one")
	if rt.conflictingMailTarget(r, []ai.AgentCall{{Name: "read_thread", Args: []byte(`{"id":"omni-threadId-same"}`)}}) {
		t.Error("往来代号指向已确认邮件时应放行")
	}
	r.Followup.Single = nil
	if !rt.conflictingMailTarget(r, []ai.AgentCall{{Name: "update_messages", Args: []byte(`{"mailIds":["S2"],"starred":true}`)}}) {
		t.Error("单一待确认焦点仍应拦截其他邮件写入")
	}
	if rt.conflictingMailTarget(r, []ai.AgentCall{{Name: "update_messages", Args: []byte(`{"mailIds":["S1"],"starred":true}`)}}) {
		t.Error("单一焦点内的写入应放行")
	}
}
