package services

import (
	"context"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

type AccountService struct {
	mgr      *profilemgr.Manager
	bus      *events.Bus
	oauthMgr *oauth.Manager
	tokenMgr *oauth.TokenManager
	syncer   SyncDriver
	outbox   *outbox.Scheduler
	app      *application.App
}

func NewAccountService(mgr *profilemgr.Manager, bus *events.Bus, tm *oauth.TokenManager) *AccountService {
	if tm == nil {
		tm = oauth.NewTokenManager()
	}
	return &AccountService{mgr: mgr, bus: bus, oauthMgr: oauth.NewManager(), tokenMgr: tm}
}

func AttachAccountRuntime(s *AccountService, app *application.App, driver SyncDriver) {
	if s == nil {
		return
	}
	if app != nil {
		s.app = app
	}
	if driver != nil {
		s.syncer = driver
	}
}

func (s *AccountService) ListProviderPresets() ([]mailproto.ProviderPreset, error) {
	return mailproto.ListProviderPresets(), nil
}

func (s *AccountService) ResolveProviderByEmail(email string) (mailproto.ProviderPreset, error) {
	return s.ResolveProviderWithProxy(email, config.AccountProxy{Mode: config.AccountProxyInherit})
}

func (s *AccountService) TestConnection(req accounts.ConnectRequest) (mailproto.ConnectionTestReport, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailproto.ConnectionTestReport{}, err
	}
	if req.ID == "" {
		if err := ensureNewMailAddress(sess, req.Email); err != nil {
			return mailproto.ConnectionTestReport{}, err
		}
	}
	if accounts.IsJMAPRequest(req) {
		return testJMAPConnection(sess, req)
	}
	if req.Protocol != "" && req.Protocol != "imap" {
		return mailproto.ConnectionTestReport{}, invalidAccountProtocol()
	}
	if req.ID != "" && strings.TrimSpace(req.Secret) == "" && strings.TrimSpace(req.ImapHost) == "" && strings.TrimSpace(req.SmtpHost) == "" {
		return s.probeExistingAccountWithProxy(sess, req.ID, req.Proxy)
	}
	p, err := accounts.ResolveDraftProxy(sess.DB, sess.Vault, req.ID, req.Proxy)
	if err != nil {
		return mailproto.ConnectionTestReport{}, err
	}
	req.Proxy = &p
	cfg := buildEndpointFromConnect(req)
	if strings.TrimSpace(cfg.Secret) == "" && req.ID != "" && sess.Vault != nil {
		if saved, ok := sess.Vault.Get(accounts.VaultImapPassKey(req.ID)); ok {
			cfg.Secret = saved
		}
	}
	ctx, cancel := context.WithTimeout(sess.Ctx, 35*time.Second)
	defer cancel()
	return mailproto.TestConnection(ctx, cfg), nil
}

func (s *AccountService) AddAccount(req accounts.ConnectRequest) (accounts.EmailAccountDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	created, err := createMailAccount(sess, req)
	if err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	if created.IsDefault {
		id := created.ID
		_, _ = s.mgr.UpdateAppSettings(config.AppSettingsPatch{DefaultSendAccountID: &id})
	}
	if s.syncer != nil {
		s.syncer.StartAccount(created.ID)
	}
	return created, nil
}

func (s *AccountService) ListAccounts() ([]accounts.EmailAccountDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return accounts.List(sess.DB, sess.Vault)
}

func (s *AccountService) UpdateAccount(req accounts.UpdateRequest) (accounts.EmailAccountDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	if needsProtocolUpdate(req) {
		current, err := accounts.GetByID(sess.DB, sess.Vault, req.ID)
		if err != nil {
			return accounts.EmailAccountDTO{}, err
		}
		if current.Protocol == "jmap" {
			return s.updateJMAPAccount(sess, current, req)
		}
		if req.JmapSessionURL != nil || req.AuthMode != nil || req.Username != nil {
			return accounts.EmailAccountDTO{}, invalidAccountProtocol()
		}
	}
	updated, err := accounts.Update(sess.DB, sess.Vault, req)
	if err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	if (req.Imap != nil || req.Smtp != nil || req.Secret != "") && s.syncer != nil {
		s.syncer.StopAccount(updated.ID)
		s.syncer.StartAccount(updated.ID)
	}
	return updated, nil
}

func (s *AccountService) SetDefaultAccount(accountID string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	id := strings.TrimSpace(accountID)
	if err := accounts.SetDefault(sess.DB, id); err != nil {
		return err
	}
	_, _ = s.mgr.UpdateAppSettings(config.AppSettingsPatch{DefaultSendAccountID: &id})
	return nil
}

func (s *AccountService) RemoveAccount(accountID string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	id := strings.TrimSpace(accountID)
	if s.syncer != nil {
		s.syncer.StopAccount(id)
	}
	if err := accounts.Remove(sess.DB, sess.Vault, id); err != nil {
		return err
	}
	accounts.RevokeProxy(sess.DB, id)
	go func() {
		_, _ = sess.Blobs.CleanOrphanBlobs(sess.DB)
	}()
	return nil
}

func (s *AccountService) TriggerSync(accountID string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	if s.syncer != nil {
		return s.syncer.TriggerSync(strings.TrimSpace(accountID))
	}
	list, _ := accounts.List(sess.DB, sess.Vault)
	now := time.Now().UnixMilli()
	for _, acc := range list {
		if accountID == "" || acc.ID == accountID {
			accounts.UpdateStatus(sess.DB, acc.ID, "connected", "", now)
			if s.bus != nil {
				s.bus.Emit(events.AccountStatus, events.AccountStatusPayload{
					AccountID: acc.ID, Status: "connected", LastSyncedAt: now,
				})
			}
		}
	}
	return nil
}
