package services

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/sysproxy"
)

func AttachAccountOutbox(s *AccountService, sched *outbox.Scheduler) {
	if s != nil && sched != nil {
		s.outbox = sched
	}
}

func (s *AccountService) GetAccountProxy(id string) (config.AccountProxy, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return config.AccountProxy{}, err
	}
	return accounts.LoadProxyWithVault(sess.DB, sess.Vault, strings.TrimSpace(id))
}

func (s *AccountService) SetAccountProxy(id string, draft config.AccountProxy) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	id = strings.TrimSpace(id)
	if _, err := accounts.GetByID(sess.DB, nil, id); err != nil {
		return err
	}
	if err := accounts.UpdateProxyWithVault(sess.DB, sess.Vault, id, draft); err != nil {
		return err
	}
	if s.outbox != nil {
		s.outbox.WakeAccount(sess.DB, id)
	}
	if s.syncer != nil {
		return s.syncer.ReconnectSync(id)
	}
	return nil
}

func (s *AccountService) TestProxyDraft(draft config.AccountProxy) (sysproxy.ProxyTestResult, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return sysproxy.ProxyTestResult{}, err
	}
	resolved, err := accounts.ResolveDraftProxy(sess.DB, sess.Vault, "", &draft)
	if err != nil {
		return sysproxy.ProxyTestResult{ErrorCode: "ERR_INVALID_INPUT", Message: apperr.MessageOf(err, "代理配置无效，请检查后重试")}, nil
	}
	return sysproxy.TestAccountProxyConnectivity(sess.Ctx, resolved), nil
}

func (s *AccountService) TestAccountProxy(id string, draft config.AccountProxy) (mailproto.ConnectionTestReport, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailproto.ConnectionTestReport{}, err
	}
	return s.probeExistingAccountWithProxy(sess, strings.TrimSpace(id), &draft)
}

func (s *AccountService) probeExistingAccountWithProxy(
	sess *profilemgr.Session, id string, draft *config.AccountProxy,
) (mailproto.ConnectionTestReport, error) {
	acc, err := accounts.GetByID(sess.DB, sess.Vault, id)
	if err != nil {
		return mailproto.ConnectionTestReport{}, err
	}
	if acc.Protocol == "jmap" {
		req := accounts.JMAPConnectRequest(acc)
		req.Proxy = draft
		return testJMAPConnection(sess, req)
	}
	ctx, cancel := context.WithTimeout(sess.Ctx, 35*time.Second)
	defer cancel()
	ep, _, err := accounts.ResolveEndpointForProxy(ctx, sess.DB, sess.Vault, s.tokenMgr, id, draft)
	if err != nil {
		return mailproto.ConnectionTestReport{}, err
	}
	ctx = sysproxy.WithAccountProxy(ctx, ep.Proxy)
	switch acc.SendMode {
	case accounts.SendReceiveOnly:
		ep.ReceiveOnly = true
	case accounts.SendGmailAPI:
		return mailproto.TestConnectionWithSendProbe(ctx, ep, "Gmail API · HTTPS 443", func(c context.Context) error {
			return outbox.ProbeGmailAPI(c, ep.Secret)
		}), nil
	case accounts.SendGraph:
		return mailproto.TestConnectionWithSendProbe(ctx, ep, "Microsoft Graph · HTTPS 443", func(c context.Context) error {
			token, err := s.tokenMgr.GetOutlookGraphToken(c, sess.Vault, id, "")
			if err != nil {
				return err
			}
			return outbox.ProbeGraphAPI(c, token)
		}), nil
	}
	return mailproto.TestConnection(ctx, ep), nil
}

func (s *AccountService) ListProviderPresets() ([]mailproto.ProviderPreset, error) {
	return mailproto.ListProviderPresets(), nil
}

func (s *AccountService) ResolveProviderByEmail(email string) (mailproto.ProviderPreset, error) {
	return s.ResolveProviderWithProxy(email, config.AccountProxy{Mode: config.AccountProxyInherit})
}

func (s *AccountService) ResolveProviderWithProxy(email string, draft config.AccountProxy) (mailproto.ProviderPreset, error) {
	if len(email) > 320 || strings.ContainsAny(email, "\x00\r\n") {
		return mailproto.ProviderPreset{}, invalidAccountProtocol()
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		p, nErr := config.NormalizeAccountProxy(draft)
		if nErr != nil {
			return mailproto.ProviderPreset{}, nErr
		}
		return mailproto.ResolveProviderForProxy(email, p), nil
	}
	p, err := accounts.ResolveDraftProxy(sess.DB, sess.Vault, "", &draft)
	if err != nil {
		return mailproto.ProviderPreset{}, err
	}
	if !p.HasOverride() {
		if acc, exists, fErr := accounts.FindByEmail(sess.DB, nil, email); fErr == nil && exists {
			if saved, lErr := accounts.LoadProxyWithVault(sess.DB, sess.Vault, acc.ID); lErr == nil {
				p = saved
			}
		}
	}
	return mailproto.ResolveProviderForProxy(email, p), nil
}
