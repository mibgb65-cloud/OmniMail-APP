package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
)

func TestOmniKnowledgeScopeContinuesAndInvalidates(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "report.txt")
	if err := os.WriteFile(file, []byte("第一版资料内容"), 0600); err != nil {
		t.Fatal(err)
	}
	f := newOmniFixture(t, false, func(n int, in string) string {
		switch n {
		case 1:
			return textReply("知识答复。")
		case 2:
			if !strings.Contains(in, "第一问") || !strings.Contains(in, "知识答复。") || strings.Contains(in, "第一版资料内容") {
				t.Error("未选资料库文件的续接丢失会话记忆")
			}
			return textReply("收到。")
		case 3:
			if strings.Contains(in, "第一问") || strings.Contains(in, "知识答复。") {
				t.Error("资料库版本变化后复用了旧记忆")
			}
			return textReply("收到。")
		}
		t.Error("多余请求")
		return textReply("收到。")
	})
	if _, err := f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{AgentKnowledgeDir: &root}); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.WorkspaceContext.Screen = "knowledge"
	req.WorkspaceContext.References = []mcpserver.WorkspaceReference{{Kind: "knowledge", ID: "report.txt"}}
	req.Prompt, req.ApprovalMode = "第一问", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	next := f.request()
	next.SessionID, next.Prompt, next.ApprovalMode = first.Session.ID, "第二问", "manual"
	second := f.wait(f.send(next), "completed")
	if second.Progress.Omni.MemoryCount != 1 || second.Content != "收到。" {
		t.Fatal("续接口未沿用资料库版本范围", second.Progress.Omni)
	}
	if err := os.WriteFile(file, []byte("第二版资料内容"), 0600); err != nil {
		t.Fatal(err)
	}
	next.Prompt = "第三问"
	third := f.wait(f.send(next), "completed")
	if third.Progress.Omni.MemoryCount != 0 || third.Content != "收到。" {
		t.Fatal("资料库变化后仍复用旧记忆", third.Progress.Omni)
	}
}
