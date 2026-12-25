package services

import (
	"context"
	"strings"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
)

func TestLibraryReplySkillCompatibility(t *testing.T) {
	id, instruction := resolveSkillInstruction("", "", "/reply-with-library 核对报价")
	if id != "reply-with-library" || !strings.Contains(instruction, "read_knowledge_file") || !strings.Contains(instruction, "ui_open_compose_prefill") {
		t.Fatalf("资料库拟稿应先读取文件再打开写信窗口，实际为 %q", instruction)
	}
	for _, legacy := range []struct{ skill, text string }{{"reply-with-kb", "核对报价"}, {"", "/reply-with-kb 核对报价"}} {
		gotID, gotInstruction := resolveSkillInstruction("", legacy.skill, legacy.text)
		if gotID != id || gotInstruction != instruction {
			t.Fatal("旧技能标识和旧命令应调用相同的资料库拟稿技能")
		}
	}
}

func TestAgentReferenceLookupAndSteering(t *testing.T) {
	boot := &aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}
	mgr := profilemgr.NewManager(boot, nil)
	t.Cleanup(mgr.Close)
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	session, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	service := NewAgentService(mgr, nil, nil)
	profile := session.Meta.ID
	_, err = session.DB.Exec(`INSERT INTO contacts(id,name,email,updated_at) VALUES ('ref-contact','例会负责人','contact@example.test',1);
 INSERT INTO drafts(id,account_id,subject,body_text,updated_at) VALUES ('ref-draft','account','例会安排','草稿正文',1)`)
	if err != nil {
		t.Fatal(err)
	}
	choices, err := service.SearchReferences(t.Context(), profile, "例会")
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) != 2 || choices[0].ID != "ref-contact" || choices[1].ID != "ref-draft" {
		t.Fatalf("引用候选错误 %+v", choices)
	}
	if _, err := service.SearchReferences(t.Context(), "another", "例会"); apperr.CodeOf(err) != apperr.CodeMcpProfileInactive {
		t.Fatal("切换空间后须拒绝旧请求")
	}
	var received string
	service.controls["turn"] = turnControl{profileID: profile, steer: func(_ context.Context, text string) error { received = text; return nil }}
	target := mcpserver.WorkspaceContextDTO{ProfileID: profile, Screen: "contacts", References: []mcpserver.WorkspaceReference{{Kind: "contact", ID: choices[0].ID}}}
	if err := service.SteerWithReferences(t.Context(), "turn", "请核对", target); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(received, "ref-contact") || strings.Contains(received, "例会负责人") {
		t.Fatal("补充任务应只使用引用 ID")
	}
	target.References[0].Kind = "invalid"
	if err := service.SteerWithReferences(t.Context(), "turn", "请核对", target); err == nil {
		t.Fatal("无效引用进入任务")
	}
}
