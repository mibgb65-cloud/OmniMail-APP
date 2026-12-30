package omniagent

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

func TestOmniToolSchemas(t *testing.T) {
	required := map[string][]string{
		"request_input":        {"question"},
		"read_selected_mail":   {"offset", "ref"},
		"automation_preview":   {"body", "start", "title"},
		"read_automations":     {"section"},
		"configure_automation": {"changes"},
		"calendar_preview":     {"body", "end", "ref", "start", "title"},
		"find_free_slots":      {"end", "minutes", "ref", "requested", "start"},
		"search_messages":      {"query"},
		"get_thread":           {"ref"},
		"reply_preview":        {"body", "ref"},
	}
	r := &Run{State: State{Sources: []Source{{Kind: "mail", Account: "a"}}}}
	e := &execution{run: r}
	for _, tool := range e.tools() {
		info, err := tool.Info(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		params, err := info.ToJSONSchema()
		if err != nil {
			t.Fatal(err)
		}
		keys := slices.Clone(params.Required)
		slices.Sort(keys)
		raw, err := json.Marshal(params)
		if err != nil || !slices.Equal(keys, required[info.Name]) || !strings.Contains(string(raw), `"additionalProperties":false`) {
			t.Errorf("%s 入参约束有误 %s", info.Name, raw)
		}
		delete(required, info.Name)
	}
	if len(required) != 0 {
		t.Fatal("缺少工具", required)
	}
	for _, skill := range []string{"triage", "schedule", "batch-draft", "reply-with-library", "unknown"} {
		r.Skill = skill
		if r.available("search_messages") || strings.Contains(r.instruction(), "search_messages") {
			t.Errorf("技能 %s 意外开启检索", skill)
		}
	}
}

func TestOmniSearchArgumentBounds(t *testing.T) {
	r := &Run{State: State{Sources: []Source{{Kind: "mail", Account: "a"}}}}
	r.Progress.Sources = []agentharness.OmniSource{{Ref: "M1"}}
	for _, args := range []string{
		`{}`, `{"query":" \" "}`, `{"query":"x","days":0}`, `{"query":"x","days":32}`,
		`{"query":"x","days":null}`, `{"query":null}`, `{"query":{"ref":"M1"}}`, `{"query":"x","days":2.5}`, `{"query":"x","days":"2"}`,
		`{"query":"x","history":true,"days":1}`, `{"query":"x","history":true,"start":"2026-01-01T00:00:00Z"}`,
		`{"query":"x","cursor":""}`, `{"query":"x","cursor":"bogus"}`, `{"query":"x","alternatives":"true"}`,
		`{"query":"x","alternatives":[{"term":"z","variants":["y"]}]}`, `{"query":"x","alternatives":[{"term":"x","variants":[""]}]}`,
		`{"query":"x","alternatives":[{"term":"x","variants":["y"],"extra":"z"}]}`,
		`{"query":"x","ref":""}`, `{"query":"x","ref":"S1"}`, `{"query":"x","ref":"M2"}`,
		`{"query":"x","query":"y"}`, `{"query":"x","qu\u0065ry":"y"}`, `{"query":"\ud800"}`, `{"query":"x","account":"b"}`, `{"query":"x","Ref":"M1"}`,
		`{"query":"x","start":"2026-01-01T00:00:00Z"}`, `{"query":"x","end":""}`,
		`{"query":"x","start":"2026-01-01T00:00:00","end":"2026-01-02T00:00:00Z"}`,
		`{"query":"x","start":"2026-02-01T00:00:00Z","end":"2026-01-01T00:00:00Z"}`,
		`{"query":"x","start":"2026-01-01T00:00:00Z","end":"2026-02-01T00:00:00.001Z"}`,
		`{"query":"x","start":"2026-01-01T00:00:00Z","end":"2026-02-01T00:00:00Z","days":1}`,
		`{"query":"` + strings.Repeat("词", 101) + `"}`,
	} {
		result := ai.AgentResponse{Calls: []ai.AgentCall{{Name: "search_messages", ID: "test", Args: json.RawMessage(args)}}}
		r.sanitizeCalls(&result)
		c := result.Calls[0]
		if c.Name != "invalid_call" || string(c.Args) != "{}" || c.Rejection == "" {
			t.Errorf("无效的查询可能进入授权或检查点 %s", args)
		}
	}
	c := ai.AgentCall{Name: "search_messages", ID: "test", Args: json.RawMessage(`{"query":"a   通知Test","days":31}`)}
	if err := r.validateCall(&c); err != nil {
		t.Fatal(err)
	}
	a, src, err := r.parse(c)
	from, until, timeErr := a.window()
	if err != nil || timeErr != nil || src.Account != "a" || a.Query != "a 通知 Test" || until.Sub(from) != 31*24*time.Hour || a.Days != nil {
		t.Fatal(a, err, timeErr)
	}
	full := strings.Repeat("A词", 50)
	if got := searchKeywords(full); got != full {
		t.Fatal("自动拆词改变了满长关键词", got)
	}
	r.Background = true
	if _, _, err = r.parse(c); err == nil {
		t.Fatal("后台任务可重放前台的检索")
	}
}
