package omniagent

import (
	"testing"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

func TestMemoryScopeTracksKnowledgeVersion(t *testing.T) {
	cfg := ai.ProviderConfig{Provider: "custom", BaseURL: "http://example.test", Model: "m"}
	s := config.AppSettings{}
	base := memoryScope(s, cfg, nil)
	first := memoryScope(s, cfg, []string{"a.md\x00v1"})
	same := memoryScope(s, cfg, []string{"a.md\x00v1"})
	next := memoryScope(s, cfg, []string{"a.md\x00v2"})
	if first == base || first != same || first == next {
		t.Fatal("资料库版本变化未隔离会话记忆")
	}
}

func TestExplicitMailRefs(t *testing.T) {
	prior := &Run{State: State{
		Sources: []Source{{Kind: "draft", ID: "draft"}},
		Extra:   []Source{{Kind: "mail", ID: "one"}, {Kind: "mail", ID: "two"}},
	}}
	r := &Run{}
	for _, tc := range []struct {
		text     string
		want     string
		explicit bool
	}{
		{"看 [M1] 草稿", "", true},
		{"M1 芯片", "", false},
		{"看 [S1]", "S1", true},
		{"看 [S88]", "S88", true},
		{"看 s1", "S1", true},
		{"看 M2", "", false},
		{"S1 型号报价", "", false},
	} {
		refs, explicit := explicitMailRefs(r, prior, tc.text)
		if explicit != tc.explicit || tc.want == "" && len(refs) != 0 || tc.want != "" && (len(refs) != 1 || !refs[tc.want]) {
			t.Errorf("%q => %v %v", tc.text, refs, explicit)
		}
	}
	if refs, explicit := explicitMailRefs(r, prior, "对比 [S1] 和 S2"); !explicit || len(refs) != 2 || !refs["S1"] || !refs["S2"] {
		t.Fatalf("混合括号与裸编号应全部识别: %v %v", refs, explicit)
	}
}
