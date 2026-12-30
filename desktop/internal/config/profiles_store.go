package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"omnimail/internal/apperr"
)

var (
	safeProfileIDRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)
	atomicWriteSeq     atomic.Uint64
)

func DefaultPersonalProfile() ProfileMeta {
	now := time.Now().UTC().Format(time.RFC3339)
	return ProfileMeta{
		ID:              "personal",
		Name:            "个人工作空间",
		Badge:           "个",
		Color:           "#141E2E",
		ThemePreference: "system",
		PinEnabled:      false,
		CreatedAt:       now,
		LastActiveAt:    now,
	}
}

func IsValidProfileID(id string) bool {
	return safeProfileIDRegex.MatchString(strings.TrimSpace(id))
}

func ResolveProfileDir(rootDataDir string, meta ProfileMeta) string {
	if cleaned := strings.TrimSpace(meta.CustomDir); cleaned != "" && filepath.IsAbs(cleaned) {
		return filepath.Clean(cleaned)
	}
	return filepath.Join(rootDataDir, "profiles", meta.ID)
}

func EnsureProfileDirectories(profileDir string) error {
	subdirs := []string{
		filepath.Join("blobs", "raw"),
		filepath.Join("blobs", "attachments"),
		"exports",
		"logs",
	}
	for _, sub := range subdirs {
		if err := os.MkdirAll(filepath.Join(profileDir, sub), 0o700); err != nil {
			return err
		}
	}
	return nil
}

func LoadRegistry(rootDataDir string) (ProfileRegistry, error) {
	path := filepath.Join(rootDataDir, "profiles.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			reg := ProfileRegistry{Version: 1, Profiles: []ProfileMeta{DefaultPersonalProfile()}}
			_ = SaveRegistry(rootDataDir, reg)
			return reg, nil
		}
		return ProfileRegistry{}, err
	}
	raw = []byte(strings.TrimPrefix(string(raw), "\uFEFF"))
	var reg ProfileRegistry
	if err := json.Unmarshal(raw, &reg); err != nil || len(reg.Profiles) == 0 {
		reg = ProfileRegistry{Version: 1, Profiles: []ProfileMeta{DefaultPersonalProfile()}}
		_ = SaveRegistry(rootDataDir, reg)
	}
	return reg, nil
}

func SaveRegistry(rootDataDir string, reg ProfileRegistry) error {
	if len(reg.Profiles) == 0 {
		return apperr.New(apperr.CodeInvalidInput, "至少需要保留一个本地工作空间")
	}
	if reg.Version == 0 {
		reg.Version = 1
	}
	if err := os.MkdirAll(rootDataDir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(rootDataDir, "profiles.json")
	return writeJSONAtomic(path, reg)
}

func LoadProfileSettings(profileDir string) AppSettings {
	def := DefaultAppSettings()
	path := filepath.Join(profileDir, "settings.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			_ = SaveProfileSettings(profileDir, def)
		}
		return def
	}
	// 旧工作空间缺失的键继承默认值；JSON 中显式保存的 false 不会被覆盖。
	loaded := def
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return def
	}
	var stored struct {
		SettingsVersion int `json:"settingsVersion"`
	}
	_ = json.Unmarshal(raw, &stored)
	migrated := stored.SettingsVersion < CurrentSettingsVersion
	if migrated {
		// 一次性把旧版默认关闭的权限迁移为开启，之后仍可手动关闭。
		loaded.OmniAdvancedPermissions = true
		loaded.SettingsVersion = CurrentSettingsVersion
	}
	loaded.AiApiKeyMasked = ""
	loaded.AiPersonalMemory, _ = normalizeAiMemory(loaded.AiPersonalMemory)
	normalizeStoredOtpSettings(&loaded)
	normalizeStoredTranslationSettings(&loaded)
	normalizeStoredMcpSettings(&loaded)
	normalizeStoredAgentSettings(&loaded)
	normalizeStoredProxySettings(&loaded)
	normalizeAppearance(&loaded)
	if loaded.SyncIntervalMinutes <= 0 {
		loaded.SyncIntervalMinutes = def.SyncIntervalMinutes
	}
	if !IsValidOfflineRetentionDays(loaded.OfflineRetentionDays) {
		loaded.OfflineRetentionDays = def.OfflineRetentionDays
	}
	if loaded.UndoSendSeconds != 5 && loaded.UndoSendSeconds != 10 && loaded.UndoSendSeconds != 20 {
		loaded.UndoSendSeconds = def.UndoSendSeconds
	}
	if loaded.AttachmentCacheLimitGb < 0 || loaded.AttachmentCacheLimitGb > 100 {
		loaded.AttachmentCacheLimitGb = def.AttachmentCacheLimitGb
	}
	if migrated {
		_ = SaveProfileSettings(profileDir, loaded)
	}
	return loaded
}

func SaveProfileSettings(profileDir string, s AppSettings) error {
	memory, err := normalizeAiMemory(s.AiPersonalMemory)
	if err != nil {
		return err
	}
	s.AiPersonalMemory = memory
	s.AiApiKeyMasked = ""
	s.OtpCloudflareTokenMasked = ""
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return err
	}
	return writeJSONAtomic(filepath.Join(profileDir, "settings.json"), s)
}

func writeJSONAtomic(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.%d.tmp", path, atomicWriteSeq.Add(1))
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	for i := range 5 {
		err = os.Rename(tmp, path)
		if err == nil {
			return nil
		}
		time.Sleep(time.Duration(i+1) * 15 * time.Millisecond)
	}
	_ = os.Remove(tmp)
	return err
}
