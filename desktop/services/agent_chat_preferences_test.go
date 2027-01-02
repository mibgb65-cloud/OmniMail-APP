package services

import (
	"encoding/json"
	"testing"

	"omnimail/internal/config"
)

func TestOmniChatPreferences(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, body string) string {
		if n == 0 {
			return `{"data":[{"id":"fixture"},{"id":"alternate","reasoning_levels":["high"]}]}`
		}
		var payload struct {
			Model  string
			Effort string `json:"reasoning_effort"`
		}
		if json.Unmarshal([]byte(body), &payload) != nil || payload.Model != "alternate" || payload.Effort != "high" {
			t.Error("确认后请求必须使用提交的对话模型及思考强度")
		}
		return textReply("完成")
	})
	profile := f.sess.Meta.ID
	options, err := f.svc.AutomationModels(t.Context(), profile, "")
	if err != nil || len(options) != 2 || options[0].ID != "alternate" {
		t.Fatal(options, err)
	}
	save := func(model string, auto bool) {
		t.Helper()
		_, err := f.svc.mgr.UpdateAppSettingsForProfile(profile, config.AppSettingsPatch{AgentOmniModel: &model, OmniAutoApprove: &auto})
		if err != nil {
			t.Fatal(err)
		}
		s := config.LoadProfileSettings(f.sess.ProfileDir)
		if s.OmniAutoApprove != auto || s.AgentOmniModel != model || s.AiModel != "fixture" || s.OmniRevision != 0 || s.AutomationRevision != 0 {
			t.Fatal("保存偏好影响了默认模型或授权范围")
		}
	}
	save("alternate", true)
	req := f.request()
	req.Model, req.Effort, req.Prompt = "alternate", "high", "只回复完成"
	out := f.send(req)
	waiting := f.wait(out, "waiting_permission")
	if waiting.Progress.Omni.ApprovalMode != "manual" {
		t.Fatal("旧请求没有显式授权时应沿用手动")
	}
	save("", false)
	f.decide(waiting, "allow", "")
	f.wait(out, "completed")
	if f.calls.Load() != 1 {
		t.Fatal("模型请求次数异常")
	}
	req.Model = "-invalid"
	if _, err := f.svc.SendTurn(t.Context(), req); err == nil {
		t.Fatal("应拒绝无效对话模型")
	}
	save("alternate", true)
	base := "http://localhost:1234"
	next, err := f.svc.mgr.UpdateAppSettingsForProfile(profile, config.AppSettingsPatch{AiBaseURL: &base})
	if err != nil || next.AgentOmniModel != "" || !next.OmniAutoApprove {
		t.Fatal("切换服务地址后应重置模型并保留执行模式", err)
	}
}
