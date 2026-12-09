package profilemgr

import (
	"database/sql"
	"os"
	"path/filepath"

	"omnimail/internal/config"
)

// InspectActiveState 仅供本地服务守卫只读探测当前活跃空间及锁屏状态，不会触发自动解锁或重新建连。
func (m *Manager) InspectActiveState() (*Session, string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != nil {
		return m.active, m.active.Meta.ID, false
	}
	bs := m.boot.ReadBootstrapState()
	reg, err := config.LoadRegistry(bs.DataDir)
	if err != nil || len(reg.Profiles) == 0 {
		return nil, bs.ActiveProfileID, false
	}
	target := findActiveMeta(reg, bs.ActiveProfileID)
	locked := target.PinEnabled && !m.unlocked[target.ID]
	return nil, target.ID, locked
}

func countAccountsQuick(rootDir string, meta config.ProfileMeta, active *Session) int {
	if active != nil && active.Meta.ID == meta.ID && active.DB != nil {
		var n int
		_ = active.DB.QueryRow(`SELECT COUNT(1) FROM accounts`).Scan(&n)
		return n
	}
	profDir := config.ResolveProfileDir(rootDir, meta)
	dbFile := filepath.Join(profDir, "mail.db")
	if _, err := os.Stat(dbFile); err != nil {
		return 0
	}
	db, err := sql.Open("sqlite", dbFile+"?mode=ro&_pragma=busy_timeout(1500)")
	if err != nil {
		return 0
	}
	defer db.Close()
	var n int
	_ = db.QueryRow(`SELECT COUNT(1) FROM accounts`).Scan(&n)
	return n
}

func (m *Manager) buildSummaryUnlocked(rootDir string, meta config.ProfileMeta) ProfileSummary {
	locked := meta.PinEnabled && !m.unlocked[meta.ID]
	return ProfileSummary{
		ID:              meta.ID,
		Name:            meta.Name,
		Badge:           meta.Badge,
		Color:           meta.Color,
		CustomDir:       meta.CustomDir,
		ProfileDir:      config.ResolveProfileDir(rootDir, meta),
		ThemePreference: meta.ThemePreference,
		PinEnabled:      meta.PinEnabled,
		Locked:          locked,
		AccountCount:    countAccountsQuick(rootDir, meta, m.active),
		CreatedAt:       meta.CreatedAt,
		LastActiveAt:    meta.LastActiveAt,
	}
}
