package ai

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestAgentImagePayloads(t *testing.T) {
	img := AgentImage{MimeType: "image/png", Data: base64.StdEncoding.EncodeToString([]byte("fake-png"))}
	in := AgentRequest{System: "s", User: "u", Images: []AgentImage{img}}
	for name, build := range map[string]func() agentObject{
		"open":   func() agentObject { return openAgentBody("m", in) },
		"claude": func() agentObject { return claudeAgentBody("m", in) },
		"gemini": func() agentObject { return geminiAgentBody(in) },
	} {
		raw, err := json.Marshal(build())
		if err != nil {
			t.Fatal(name, err)
		}
		if !strings.Contains(string(raw), "image/png") || !strings.Contains(string(raw), img.Data) {
			t.Fatalf("%s 缺少图片内容: %s", name, raw)
		}
	}
	if validateAgentImages([]AgentImage{img, img, img, img, img}) == nil {
		t.Fatal("超过 4 张图片未拒绝")
	}
	if validateAgentImages([]AgentImage{{MimeType: "text/plain", Data: img.Data}}) == nil {
		t.Fatal("非法图片类型未拒绝")
	}
	if validateAgentImages([]AgentImage{{MimeType: "image/png", Data: "%%%"}}) == nil {
		t.Fatal("非法 base64 未拒绝")
	}
}
