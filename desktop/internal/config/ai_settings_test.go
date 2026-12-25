package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAiMemoryIsLocalAndClearable(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	memory := "  只列出待办\n保留截止日期  "
	next := ApplySettingsPatch(DefaultAppSettings(), AppSettingsPatch{AiPersonalMemory: &memory})
	if err := SaveProfileSettings(first, next); err != nil {
		t.Fatal(err)
	}
	if LoadProfileSettings(second).AiPersonalMemory != "" || LoadProfileSettings(first).AiPersonalMemory != strings.TrimSpace(memory) {
		t.Fatal("工作空间记忆未独立保存")
	}
	for _, invalid := range []string{strings.Repeat("字", 2001), "x\x00", "-----BEGIN PRIVATE KEY-----"} {
		next.AiPersonalMemory = invalid
		if SaveProfileSettings(first, next) == nil || LoadProfileSettings(first).AiPersonalMemory != strings.TrimSpace(memory) {
			t.Fatal("无效记忆覆盖了原设置")
		}
	}
	empty := "   "
	next = ApplySettingsPatch(LoadProfileSettings(first), AppSettingsPatch{AiPersonalMemory: &empty})
	if err := SaveProfileSettings(first, next); err != nil || LoadProfileSettings(first).AiPersonalMemory != "" {
		t.Fatal("记忆未清空")
	}
}

func TestAutoSummarySettingDefaultsOffAndPersists(t *testing.T) {
	dir := t.TempDir()
	if DefaultAppSettings().AiAutoSummarizeOnOpen {
		t.Fatal("默认不能自动发送邮件内容")
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"aiEnabled":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy := LoadProfileSettings(dir)
	if !legacy.AiEnabled || legacy.AiAutoSummarizeOnOpen {
		t.Fatal("升级已有配置不能隐式开启自动摘要")
	}
	for _, enabled := range []bool{true, false} {
		patched := ApplySettingsPatch(LoadProfileSettings(dir), AppSettingsPatch{AiAutoSummarizeOnOpen: &enabled})
		if err := SaveProfileSettings(dir, patched); err != nil {
			t.Fatal(err)
		}
		if got := LoadProfileSettings(dir); got.AiAutoSummarizeOnOpen != enabled || !got.AiEnabled {
			t.Fatal("持久化自动摘要设置不应改变总开关")
		}
	}
}
