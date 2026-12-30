package omniagent

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/profilemgr"
)

func TestCallKeyDefaultsAndThreadAlias(t *testing.T) {
	sources := []agentharness.OmniSource{
		{Ref: "S1", Kind: "mail", ID: "one"},
		{Ref: "S2", Kind: "mail", ID: "two"},
	}
	r := &Run{ID: "run", State: State{
		Extra:    []Source{{Kind: "mail", ID: "one"}, {Kind: "mail", ID: "two"}},
		Progress: agentharness.OmniProgress{Sources: sources},
	}}
	reads, sess := &WorkspaceReads{}, &profilemgr.Session{Ctx: context.Background()}
	reads.putKey(sess, r.ID, "omni-threadId-test", "one")
	rt := Runtime{Session: sess, WorkspaceReads: reads}
	key := func(name, args string) string {
		return rt.callKey(r, ai.AgentCall{Name: name, Args: []byte(args)})
	}
	if key("create_draft", `{"body":"x"}`) != key("create_draft", `{"mode":"new","to":[],"subject":"","replyToMailId":"S2","body":"x"}`) {
		t.Fatal("新草稿默认模式和忽略的原信字段应归一")
	}
	if key("ui_open_compose_prefill", `{"replyToMailId":"S1","body":"x"}`) != key("ui_open_compose_prefill", `{"mode":"reply","replyToMailId":"one","body":"x"}`) {
		t.Fatal("写信默认回复模式应归一")
	}
	if key("update_draft", `{"draftId":"d1","body":"x"}`) != key("update_draft", `{"draftId":"draftmsg-d1","body":"x"}`) {
		t.Fatal("草稿编号前缀应归一")
	}
	startMs := time.Date(2027, 1, 12, 8, 0, 0, 0, time.UTC).UnixMilli()
	endMs := startMs + 3600000
	byISO := fmt.Sprintf(`{"title":" 合成预约 ","startTime":"2027-01-12T16:00:00+08:00","endAtMs":%d}`, endMs)
	byMS := fmt.Sprintf(`{"title":"合成预约","startAtMs":%d,"endAtMs":%d}`, startMs, endMs)
	if key("upsert_calendar_event", byISO) != key("upsert_calendar_event", byMS) {
		t.Fatal("日程等价时间写法应归一")
	}
	updateBase := fmt.Sprintf(`{"uid":"event1","title":"会议","startAtMs":%d,"endAtMs":%d}`, startMs, endMs)
	if key("upsert_calendar_event", updateBase) == key("upsert_calendar_event", updateBase[:len(updateBase)-1]+`,"location":""}`) {
		t.Fatal("更新日程显式清空字段不应与缺省保留合并")
	}
	newBase := fmt.Sprintf(`{"title":"会议","startAtMs":%d,"endAtMs":%d}`, startMs, endMs)
	if key("upsert_calendar_event", newBase) != key("upsert_calendar_event", newBase[:len(newBase)-1]+`,"location":""}`) {
		t.Fatal("新建日程空可选字段应与缺省归一")
	}
	byAlias := ai.AgentCall{Name: "read_thread", Args: []byte(`{"id":"omni-threadId-test","cursor":""}`)}
	byRef := ai.AgentCall{Name: "read_thread", Args: []byte(`{"id":"S1","pageSize":8}`)}
	if rt.callKey(r, byAlias) != rt.callKey(r, byRef) {
		t.Fatal("往来代号与资料编号应归一为同一目标")
	}
	lower := ai.AgentCall{Name: "get_message", Args: []byte(`{"mailId":"s1"}`)}
	byID := ai.AgentCall{Name: "get_message", Args: []byte(`{"mailId":"one","format":"text","offset":0,"limit":2500}`)}
	if rt.callKey(r, lower) != rt.callKey(r, byID) {
		t.Fatal("读信默认字段应与缺省归一")
	}
	if rt.lookupKey(r, lower) != rt.lookupKey(r, byID) {
		t.Fatal("大小写资料编号与真实 ID 应共用读取复用键")
	}
	if rt.lookupKey(r, byAlias) != rt.lookupKey(r, byRef) {
		t.Fatal("往来代号与资料编号应共用读取复用键")
	}
	round := func(call ai.AgentCall) ai.AgentResponse {
		call.Result = "已打开"
		return ai.AgentResponse{Calls: []ai.AgentCall{call}}
	}
	r.Rounds = []ai.AgentResponse{round(byAlias), round(byRef)}
	if !rt.repeated(r, round(byAlias)) {
		t.Fatal("往来代号与资料编号交替读取同一目标应判定重复")
	}
}

func TestReadOnlyContinuationPrompt(t *testing.T) {
	r := &Run{Prompt: "继续", State: State{Followup: &mailFollowup{Legacy: true}}}
	r.workspaceTools = map[string]workspaceTool{"read_thread": {readOnly: true}}
	text := r.instruction()
	if !strings.Contains(text, "只读续接") {
		t.Fatal("只读续接缺少作用范围说明")
	}
	for _, banned := range []string{"拟稿", "写入或发信", "reply_preview", "创建草稿"} {
		if strings.Contains(text, banned) {
			t.Fatalf("只读续接仍引导不可用能力 %q", banned)
		}
	}
}
