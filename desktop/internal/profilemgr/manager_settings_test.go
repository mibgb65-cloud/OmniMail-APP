package profilemgr

import (
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
)

func TestUpdateAppSettingsForProfileRejectsStaleSpace(t *testing.T) {
	boot := &memBootstrap{state: BootstrapState{
		DataDir: t.TempDir(), Initialized: true, ActiveProfileID: "personal",
	}}
	mgr := NewManager(boot, events.NewBus())
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	en, zh, compact := "en-US", "zh-CN", "compact"
	if _, err := mgr.UpdateAppSettingsForProfile("personal", config.AppSettingsPatch{Language: &en}); err != nil {
		t.Fatal(err)
	}
	other, err := mgr.CreateProfile(CreateProfileRequest{Name: "另一空间", ThemePreference: "dark"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SwitchProfile(other.ID, ""); err != nil {
		t.Fatal(err)
	}
	// 切换前空间延迟到达的设置请求必须被拒绝，不能写入当前空间。
	if _, err := mgr.UpdateAppSettingsForProfile("personal", config.AppSettingsPatch{Density: &compact, Language: &zh}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("旧空间设置请求应被拒绝，实际错误：%v", err)
	}
	otherDir := config.ResolveProfileDir(boot.state.DataDir, config.ProfileMeta{ID: other.ID, Name: "另一空间"})
	if got := config.LoadProfileSettings(otherDir); got.Density != config.DefaultAppSettings().Density {
		t.Fatalf("新空间密度被旧请求修改：%+v", got)
	}
	if _, err := mgr.UpdateAppSettingsForProfile(other.ID, config.AppSettingsPatch{Language: &en}); err != nil {
		t.Fatalf("当前空间设置应保存成功：%v", err)
	}
	if got := config.LoadProfileSettings(otherDir); got.Language != en {
		t.Fatalf("当前空间设置未保存：%+v", got)
	}
	if _, err := mgr.SwitchProfile("personal", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.UpdateAppSettingsForProfile(other.ID, config.AppSettingsPatch{Density: &compact}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("切回后旧空间请求仍应被拒绝：%v", err)
	}
	personalDir := config.ResolveProfileDir(boot.state.DataDir, config.ProfileMeta{ID: "personal", Name: "个人空间"})
	if got := config.LoadProfileSettings(personalDir); got.Density == "compact" {
		t.Fatalf("切回后的活动空间被旧请求修改：%+v", got)
	}
}
