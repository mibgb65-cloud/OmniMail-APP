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

func TestSpamTrashPositionRoundTrip(t *testing.T) {
	dir := t.TempDir()
	for _, raw := range []string{`{}`, `{"spamTrashPosition":"unknown"}`} {
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if got := LoadProfileSettings(dir).SpamTrashPosition; got != SpamTrashAfterArchive {
			t.Fatalf("旧配置或无效值应显示在归档下方，得到 %q", got)
		}
	}
	bottom, invalid := SpamTrashAtBottom, "other"
	next := ApplySettingsPatch(DefaultAppSettings(), AppSettingsPatch{SpamTrashPosition: &bottom})
	if err := SaveProfileSettings(dir, next); err != nil {
		t.Fatal(err)
	}
	loaded := LoadProfileSettings(dir)
	if got := ApplySettingsPatch(loaded, AppSettingsPatch{SpamTrashPosition: &invalid}).SpamTrashPosition; got != bottom {
		t.Fatalf("已保存的底部位置丢失，得到 %q", got)
	}
	if got := DefaultAppSettings().SpamTrashPosition; got != SpamTrashAfterArchive {
		t.Fatal("新空间应在归档下方显示")
	}
}

func TestCornerRadiusSettings(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"cornerRadius":"giant"}`), 0600); err != nil {
		t.Fatal(err)
	}
	current := LoadProfileSettings(dir)
	if current.CornerRadius != CornerRadiusMedium || DefaultAppSettings().CornerRadius != CornerRadiusMedium {
		t.Fatal("默认圆角应为中档")
	}
	for _, v := range []string{CornerRadiusSmall, CornerRadiusLarge, CornerRadiusMedium} {
		next := ApplySettingsPatch(current, AppSettingsPatch{CornerRadius: &v})
		if err := SaveProfileSettings(dir, next); err != nil {
			t.Fatal(err)
		}
		current = LoadProfileSettings(dir)
		bad := "invalid"
		if current.CornerRadius != v || ApplySettingsPatch(current, AppSettingsPatch{CornerRadius: &bad}).CornerRadius != v {
			t.Fatalf("圆角选项未保存或被无效值覆盖 %q", v)
		}
	}
}

func TestComposeDisplayModeRoundTrip(t *testing.T) {
	dir := t.TempDir()
	for _, raw := range []string{`{}`, `{"composeDisplayMode":"other"}`} {
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if got := LoadProfileSettings(dir).ComposeDisplayMode; got != ComposeDisplayPane {
			t.Fatalf("旧配置和异常值应默认使用阅读区，得到 %q", got)
		}
	}
	current := DefaultAppSettings()
	for _, mode := range []string{ComposeDisplayPopup, ComposeDisplayPane} {
		current = ApplySettingsPatch(current, AppSettingsPatch{ComposeDisplayMode: &mode})
		if err := SaveProfileSettings(dir, current); err != nil {
			t.Fatal(err)
		}
		current = LoadProfileSettings(dir)
		bad := "other"
		if current.ComposeDisplayMode != mode || ApplySettingsPatch(current, AppSettingsPatch{ComposeDisplayMode: &bad}).ComposeDisplayMode != mode {
			t.Fatalf("写信方式未保存或被非法值覆盖，期望 %q", mode)
		}
	}
}

func TestThreadOrderRoundTrip(t *testing.T) {
	dir := t.TempDir()
	for _, raw := range []string{`{}`, `{"threadOrder":"invalid"}`} {
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if got := LoadProfileSettings(dir).ThreadOrder; got != ThreadNewestFirst {
			t.Fatalf("旧设置应默认最新在前，得到 %q", got)
		}
	}
	current := DefaultAppSettings()
	for _, order := range []string{ThreadOldestFirst, ThreadNewestFirst} {
		current = ApplySettingsPatch(current, AppSettingsPatch{ThreadOrder: &order})
		if err := SaveProfileSettings(dir, current); err != nil {
			t.Fatal(err)
		}
		current = LoadProfileSettings(dir)
		bad := "other"
		if current.ThreadOrder != order || ApplySettingsPatch(current, AppSettingsPatch{ThreadOrder: &bad}).ThreadOrder != order {
			t.Fatalf("会话内邮件顺序未保存或被非法值覆盖，期望 %q", order)
		}
	}
}
