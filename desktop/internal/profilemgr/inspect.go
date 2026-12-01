package profilemgr

import "omnimail/internal/config"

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
