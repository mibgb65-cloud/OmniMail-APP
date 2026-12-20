package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAiSharingPersistsPerProfile(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(first, "settings.json"), []byte(`{"aiIncludeSenderAndAttachments":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	old := LoadProfileSettings(first)
	if !old.AiIncludeSenderAndAttachments || !old.AiIncludeChatHistory || old.AiIncludeSenderName || old.AiIncludeRecipientNames || old.AiIncludeCcNames || old.AiIncludeSentAt || old.AiIncludePriority {
		t.Fatal("旧版范围未正确继承")
	}
	yes, no := true, false
	next := ApplySettingsPatch(old, AppSettingsPatch{AiIncludeSenderName: &yes, AiIncludeRecipientNames: &yes, AiIncludeCcNames: &yes, AiIncludePriority: &yes, AiIncludeSentAt: &yes, AiIncludeChatHistory: &no})
	if err := SaveProfileSettings(first, next); err != nil {
		t.Fatal(err)
	}
	restored := LoadProfileSettings(first)
	if !restored.AiIncludeSenderAndAttachments || !restored.AiIncludeSenderName || !restored.AiIncludeRecipientNames || !restored.AiIncludeCcNames || !restored.AiIncludePriority || !restored.AiIncludeSentAt || restored.AiIncludeChatHistory {
		t.Fatal("共享开关保存后未恢复")
	}
	if other := LoadProfileSettings(second); other.AiIncludeSenderName || other.AiIncludeSenderAndAttachments || !other.AiIncludeChatHistory {
		t.Fatal("工作空间设置串用")
	}
}
