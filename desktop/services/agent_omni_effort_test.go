package services

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
)

func TestOmniEffortSelection(t *testing.T) {
	f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, _ string) {
		if n == 0 {
			_, _ = w.Write([]byte(`{"data":[{"id":"other","reasoning_levels":["medium"]},{"id":"fixture","supported_reasoning_levels":[{"effort":"none"},{"effort":"low"},{"effort":"high"},{"effort":"max"}]}]}`))
			return
		}
		http.Error(w, `{"error":{"param":"reasoning_effort","message":"not supported"}}`, http.StatusBadRequest)
	})
	option, err := f.svc.GetOmniModelOptions(t.Context(), f.sess.Meta.ID)
	if err != nil || !slices.Equal(option.Efforts, []string{"none", "low", "high", "max"}) {
		t.Fatal("未读取目标模型的声明", err)
	}
	engine := omniagent.Probe(f.sess, config.LoadProfileSettings(f.sess.ProfileDir))
	if len(engine.Models) != 1 || !slices.Contains(engine.Models[0].Efforts, "high") {
		t.Fatal("未返回渠道的可选档位")
	}
	req := f.request()
	req.Effort, req.SubmissionID = "medium", "effort-one"
	if _, err := f.svc.SendTurn(t.Context(), req); err == nil || f.count("omni_runs") != 0 {
		t.Fatal("应在创建任务前拒绝无效档位")
	}
	req.Effort = "high"
	out := f.send(req)
	turn := f.wait(out, "failed")
	if !strings.Contains(turn.Content, "思考强度") || f.calls.Load() != 1 {
		t.Fatal("服务拒绝档位时应提示更改设置")
	}
	if f.send(req).AssistantTurn.ID != turn.ID {
		t.Fatal("相同请求未能去重")
	}
	req.Effort = "low"
	if _, err := f.svc.SendTurn(t.Context(), req); err == nil {
		t.Fatal("不同档位不应共用提交编号")
	}
}

func TestOmniModelRefresh(t *testing.T) {
	var fetches atomic.Int32
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n != 0 {
			t.Error("查询模型能力触发了推理")
		}
		if fetches.Add(1) == 1 {
			return `{"data":[{"id":"fixture","reasoning_levels":["focused-v2","none"],"default_reasoning_effort":"focused-v2"}]}`
		}
		return `{"data":[{"id":"fixture","reasoning":true}]}`
	})
	ctx := t.Context()
	s := config.LoadProfileSettings(f.sess.ProfileDir)
	settings := NewAiService(f.svc.mgr, nil)
	refresh := func() agentharness.EngineModelOptionDTO {
		t.Helper()
		ids, err := settings.FetchAiModels(ctx, ai.ModelsRequest{Provider: s.AiProvider, BaseURL: s.AiBaseURL})
		if err != nil || !slices.Equal(ids, []string{"fixture"}) {
			t.Fatal("设置页未获取模型", err)
		}
		option, err := f.svc.GetOmniModelOptions(ctx, f.sess.Meta.ID)
		if err != nil {
			t.Fatal(err)
		}
		return option
	}
	option := refresh()
	if option.DefaultEffort != "focused-v2" || !slices.Equal(option.Efforts, []string{"focused-v2", "none"}) || fetches.Load() != 1 {
		t.Fatal("侧栏未复用设置中获取的自定义档位")
	}
	cfg, err := ai.AgentProvider(f.sess, s)
	if err != nil || ai.ValidateAgentEffort(f.sess, cfg, "focused-v2") != nil {
		t.Fatal("应接受已声明的档位")
	}
	other := cfg
	other.APIKey = "different"
	if ai.ValidateAgentEffort(f.sess, other, "focused-v2") == nil {
		t.Fatal("不同凭据之间不应共享档位")
	}
	other = cfg
	other.BaseURL += "/different"
	if ai.ValidateAgentEffort(f.sess, other, "focused-v2") == nil {
		t.Fatal("不同端点之间不应共享档位")
	}
	option = refresh()
	if option.DefaultEffort != "" || len(option.Efforts) != 0 || fetches.Load() != 2 || ai.ValidateAgentEffort(f.sess, cfg, "focused-v2") == nil {
		t.Fatal("刷新后仍接受过期档位")
	}
}

func TestOmniLiveToolProgress(t *testing.T) {
	f := newOmniFixture(t, false, func(_ int, in string) string {
		if strings.Contains(in, `"reasoning_effort"`) {
			t.Error("默认强度不应改变兼容请求")
		}
		reply := toolReply(readFirst, toolRequest{"request_input", `{"question":"请指定格式"}`})
		return strings.Replace(reply, `"message":{`, `"message":{"reasoning_content":"private-marker",`, 1)
	})
	rt := f.svc.omni(f.sess)
	var observed []string
	rt.Notify = func(r *omniagent.Run, _ string) {
		p := r.Progress
		raw, _ := json.Marshal(p)
		if strings.Contains(string(raw), "private-marker") || strings.Contains(string(raw), "offset") {
			t.Error("进度泄露了模型协议或工具参数")
		}
		if p.ActiveTool != "" {
			if p.StartedAt <= 0 || r.Status != "running" {
				t.Error("活动工具缺少运行计时")
			}
			observed = append(observed, p.ActiveTool)
		}
	}
	sub, err := rt.Begin(t.Context(), omniagent.Request{
		Prompt: "请核对", Session: agentharness.AgentSessionDTO{Title: "任务"},
		Sources: []omniagent.Source{{Kind: "mail", ID: "one", Account: "a"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Execute(t.Context(), sub.Run); err != nil {
		t.Fatal(err)
	}
	p := sub.Run.Progress
	if !slices.Equal(observed, []string{"read_selected_mail", "request_input"}) || sub.Run.Status != "waiting_input" ||
		p.StartedAt != 0 || p.ActiveTool != "" || p.Tools != 1 || !p.Sources[0].Read {
		t.Fatalf("活动工具或暂停状态错误 %v %s", observed, sub.Run.Status)
	}
}
