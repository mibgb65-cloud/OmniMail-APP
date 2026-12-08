package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMailListStyleDefaultsAndPatchValidation(t *testing.T) {
	def := DefaultAppSettings()
	if def.MailListStyle != MailListStyleCard {
		t.Fatalf("默认邮件列表样式应为 card，实际为 %q", def.MailListStyle)
	}

	divider := MailListStyleDivider
	updated := ApplySettingsPatch(def, AppSettingsPatch{MailListStyle: &divider})
	if updated.MailListStyle != MailListStyleDivider {
		t.Fatalf("合法值 divider 应生效，实际为 %q", updated.MailListStyle)
	}

	invalid := "grid"
	kept := ApplySettingsPatch(updated, AppSettingsPatch{MailListStyle: &invalid})
	if kept.MailListStyle != MailListStyleDivider {
		t.Fatalf("非法值应被忽略并保留原值，实际为 %q", kept.MailListStyle)
	}

	card := MailListStyleCard
	restored := ApplySettingsPatch(kept, AppSettingsPatch{MailListStyle: &card})
	if restored.MailListStyle != MailListStyleCard {
		t.Fatalf("合法值 card 应生效，实际为 %q", restored.MailListStyle)
	}
}

func TestLoadProfileSettingsNormalizesInvalidMailListStyle(t *testing.T) {
	dir := t.TempDir()
	raw := []byte(`{"mailListStyle":"unexpected"}`)
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), raw, 0o600); err != nil {
		t.Fatalf("写入测试配置失败: %v", err)
	}
	loaded := LoadProfileSettings(dir)
	if loaded.MailListStyle != MailListStyleCard {
		t.Fatalf("磁盘异常样式应回落默认 card，实际为 %q", loaded.MailListStyle)
	}
}
