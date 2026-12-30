package profilemgr

import (
	"context"
	"sync"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/ai/modelinfo"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailrepair"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

type Manager struct {
	mu       sync.Mutex
	hookWG   sync.WaitGroup
	boot     BootstrapAdapter
	bus      *events.Bus
	pinGuard *security.PINGuard
	unlocked map[string]bool
	active   *Session
	hooks    []SessionHook
}

func NewManager(boot BootstrapAdapter, bus *events.Bus) *Manager {
	return &Manager{
		boot:     boot,
		bus:      bus,
		pinGuard: security.NewPINGuard(),
		unlocked: make(map[string]bool),
	}
}

func (m *Manager) RegisterHook(h SessionHook) {
	m.mu.Lock()
	m.hooks = append(m.hooks, h)
	if sess := m.active; sess != nil {
		m.mu.Unlock()
		h.OnSessionOpened(sess)
		return
	}
	m.mu.Unlock()
}

func findActiveMeta(reg config.ProfileRegistry, activeID string) config.ProfileMeta {
	for _, p := range reg.Profiles {
		if p.ID == activeID {
			return p
		}
	}
	return reg.Profiles[0]
}

// InitStartup 在应用启动或完成初始化时加载空间注册表，若未设 PIN 则直接打开活跃空间。
func (m *Manager) InitStartup() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bs := m.boot.ReadBootstrapState()
	reg, err := config.LoadRegistry(bs.DataDir)
	if err != nil {
		return err
	}
	target := findActiveMeta(reg, bs.ActiveProfileID)
	if bs.ActiveProfileID != target.ID || bs.LaunchBehavior == "" {
		bs.ActiveProfileID = target.ID
		if bs.LaunchBehavior == "" {
			bs.LaunchBehavior = "last-profile"
		}
		if bs.Initialized {
			_ = m.boot.WriteBootstrapState(bs)
		}
	}
	if target.PinEnabled && !m.unlocked[target.ID] {
		return nil
	}
	return m.openSessionUnlocked(bs.DataDir, target)
}

func (m *Manager) openSessionUnlocked(rootDir string, meta config.ProfileMeta) error {
	m.closeActiveUnlocked()
	profDir := config.ResolveProfileDir(rootDir, meta)
	if err := config.EnsureProfileDirectories(profDir); err != nil {
		return err
	}
	db, err := storage.OpenProfileDB(profDir)
	if err != nil {
		return err
	}
	vault, err := security.OpenVault(meta.ID, profDir)
	if err != nil {
		_ = storage.CheckpointAndClose(db)
		return err
	}
	blobs := storage.NewBlobStore(profDir)
	_ = mailrepair.MigrateLegacyMailData(db, blobs)
	migrateAiEndpointKey(vault, config.LoadProfileSettings(profDir))
	ctx, cancel := context.WithCancel(context.Background())
	accounts.RegisterProxyRoutes(db, vault)
	sess := &Session{
		ModelCatalog: &modelinfo.Cache{},
		Meta:         meta, ProfileDir: profDir, DB: db, Vault: vault,
		Blobs: blobs, Ctx: ctx, Cancel: cancel,
	}
	m.active = sess
	activateProxySettings(config.LoadProfileSettings(profDir))
	hooks := append([]SessionHook(nil), m.hooks...)
	m.hookWG.Add(1)
	go func() {
		defer m.hookWG.Done()
		for _, h := range hooks {
			if sess.Ctx.Err() != nil {
				return
			}
			h.OnSessionOpened(sess)
		}
	}()
	return nil
}

func (m *Manager) closeActiveUnlocked() {
	if m.active == nil {
		return
	}
	sess := m.active
	m.active = nil
	sess.Cancel()
	accounts.ReleaseProxyRoutes(sess.DB)
	activateProxySettings(config.DefaultAppSettings())
	for _, h := range m.hooks {
		h.OnSessionClosing(sess)
	}
	_ = storage.CheckpointAndClose(sess.DB)
}

func (m *Manager) Close() {
	m.mu.Lock()
	if m.active != nil {
		m.active.Cancel()
	}
	m.mu.Unlock()
	m.hookWG.Wait()
	m.mu.Lock()
	m.closeActiveUnlocked()
	m.mu.Unlock()
	m.hookWG.Wait()
}

func (m *Manager) ActiveSession() (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != nil {
		return m.active, nil
	}
	bs := m.boot.ReadBootstrapState()
	reg, err := config.LoadRegistry(bs.DataDir)
	if err != nil {
		return nil, err
	}
	target := findActiveMeta(reg, bs.ActiveProfileID)
	if target.PinEnabled && !m.unlocked[target.ID] {
		return nil, apperr.New(apperr.CodePinRequired, "当前工作空间已上锁，请输入 PIN 解锁")
	}
	if err := m.openSessionUnlocked(bs.DataDir, target); err != nil {
		return nil, err
	}
	return m.active, nil
}

func nowISO() string { return time.Now().UTC().Format(time.RFC3339) }
