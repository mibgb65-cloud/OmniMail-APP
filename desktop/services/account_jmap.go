package services

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"omnimail/internal/sysproxy"
)

func invalidAccountProtocol() error {
	return apperr.New(apperr.CodeInvalidInput, "邮箱协议与账户设置不匹配")
}

func jmapProbeError(report jmap.ProbeResult) error {
	code := report.ErrorCode
	if code == "" {
		code = apperr.CodeConnFailed
	}
	return apperr.New(code, report.Summary)
}

func validJMAPRequest(req accounts.ConnectRequest) bool {
	return (req.Protocol == "" || req.Protocol == "jmap") &&
		(req.Provider == "" || req.Provider == "jmap" || req.Provider == "fastmail")
}

func createJMAPAccount(sess *profilemgr.Session, req accounts.ConnectRequest) (accounts.EmailAccountDTO, error) {
	if !validJMAPRequest(req) {
		return accounts.EmailAccountDTO{}, invalidAccountProtocol()
	}
	ctx, cancel := context.WithTimeout(sess.Ctx, 35*time.Second)
	defer cancel()
	// 即使前端曾验证，也需要在可信边界验证真实账户 ID 与可用能力。
	p, err := accounts.ResolveDraftProxy(sess.DB, sess.Vault, "", req.Proxy)
	if err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	report := jmap.TestConnection(sysproxy.WithAccountProxy(ctx, p), accounts.JMAPConfig(req))
	if !report.OK {
		return accounts.EmailAccountDTO{}, jmapProbeError(report)
	}
	return accounts.CreateJMAP(sess.DB, sess.Vault, req, report)
}

func jmapConfigForProbe(sess *profilemgr.Session, req accounts.ConnectRequest) (jmap.Config, error) {
	cfg := accounts.JMAPConfig(req)
	if req.ID == "" {
		return cfg, nil
	}
	cur, err := accounts.GetByID(sess.DB, sess.Vault, req.ID)
	if err != nil || cur.Protocol != "jmap" || !strings.EqualFold(cur.Email, cfg.Email) {
		return cfg, invalidAccountProtocol()
	}
	if cfg.Secret == "" {
		if cfg.SessionURL != cur.JmapSessionURL || cfg.AuthMode != cur.AuthMode ||
			cfg.Username != cur.Username || cfg.CertFingerprint != cur.CertFingerprint {
			return cfg, apperr.New(apperr.CodeInvalidInput, "更改 JMAP 服务地址、用户名、证书或认证方式时，请重新填写凭据")
		}
		if sess.Vault != nil {
			cfg.Secret, _ = sess.Vault.Get(accounts.VaultJMAPKey(req.ID))
		}
	}
	return cfg, nil
}

func testJMAPConnection(sess *profilemgr.Session, req accounts.ConnectRequest) (mailproto.ConnectionTestReport, error) {
	if !validJMAPRequest(req) {
		return mailproto.ConnectionTestReport{}, invalidAccountProtocol()
	}
	cfg, err := jmapConfigForProbe(sess, req)
	if err != nil {
		return mailproto.ConnectionTestReport{}, err
	}
	ctx, cancel := context.WithTimeout(sess.Ctx, 35*time.Second)
	defer cancel()
	p, err := accounts.ResolveDraftProxy(sess.DB, sess.Vault, req.ID, req.Proxy)
	if err != nil {
		return mailproto.ConnectionTestReport{}, err
	}
	report := jmap.TestConnection(sysproxy.WithAccountProxy(ctx, p), cfg)
	if report.OK && req.ID != "" {
		if err := accounts.CheckJMAPAccount(sess.DB, req.ID, report.AccountID); err != nil {
			return mailproto.ConnectionTestReport{}, err
		}
	}
	return report.ConnectionTestReport, nil
}

func needsProtocolUpdate(req accounts.UpdateRequest) bool {
	return req.JmapSessionURL != nil || req.AuthMode != nil || req.Username != nil || req.ImapIdle != nil ||
		req.CertFingerprint != nil || req.Secret != "" || req.Imap != nil || req.Smtp != nil
}

func (s *AccountService) updateJMAPAccount(sess *profilemgr.Session, cur accounts.EmailAccountDTO, req accounts.UpdateRequest) (accounts.EmailAccountDTO, error) {
	if req.Imap != nil || req.Smtp != nil {
		return accounts.EmailAccountDTO{}, invalidAccountProtocol()
	}
	probeRequired := req.JmapSessionURL != nil || req.AuthMode != nil || req.Username != nil || req.CertFingerprint != nil || req.Secret != ""
	connect := accounts.JMAPConnectRequest(cur)
	if req.JmapSessionURL != nil {
		connect.JmapSessionURL = *req.JmapSessionURL
	}
	if req.AuthMode != nil {
		connect.AuthMode = *req.AuthMode
	}
	if req.Username != nil {
		connect.Username = *req.Username
	}
	if req.CertFingerprint != nil {
		connect.CertFingerprint = *req.CertFingerprint
	}
	connect.Secret = req.Secret
	var cfg jmap.Config
	var report jmap.ProbeResult
	if probeRequired {
		var err error
		cfg, err = jmapConfigForProbe(sess, connect)
		if err != nil {
			return accounts.EmailAccountDTO{}, err
		}
		routeCtx, routeErr := accounts.ContextWithProxy(sess.Ctx, sess.DB, cur.ID)
		if routeErr != nil {
			return accounts.EmailAccountDTO{}, routeErr
		}
		probeCtx, cancel := context.WithTimeout(routeCtx, 35*time.Second)
		report = jmap.TestConnection(probeCtx, cfg)
		cancel()
		if !report.OK {
			return accounts.EmailAccountDTO{}, jmapProbeError(report)
		}
	}
	if s.syncer != nil {
		s.syncer.StopAccount(cur.ID)
		defer s.syncer.StartAccount(cur.ID)
	}
	if probeRequired {
		if err := accounts.SaveJMAPConfig(sess.DB, sess.Vault, cur.ID, cfg, report); err != nil {
			return accounts.EmailAccountDTO{}, err
		}
		req.Secret, req.CertFingerprint = "", nil
	}
	return accounts.Update(sess.DB, sess.Vault, req)
}

func (s *AccountService) ReconnectJMAP(accountID string) error {
	if s.syncer == nil {
		return apperr.New(apperr.CodeConnFailed, "同步服务尚未就绪")
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	account, err := accounts.GetByID(sess.DB, sess.Vault, strings.TrimSpace(accountID))
	if err != nil {
		return err
	}
	if account.Protocol != "jmap" || !account.ImapIdle {
		return apperr.New(apperr.CodeInvalidInput, "请先开启该账户的 JMAP 实时推送")
	}
	s.syncer.StopAccount(account.ID)
	s.syncer.StartAccount(account.ID)
	return nil
}

// ReconnectSync 主动中断指定账户（空串表示全部账户）当前挂起的同步连接并立即重新建立同步会话。
func (s *AccountService) ReconnectSync(accountID string) error {
	if s.syncer == nil {
		return apperr.New(apperr.CodeConnFailed, "同步服务尚未就绪")
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	id := strings.TrimSpace(accountID)
	if id != "" {
		if _, err := accounts.GetByID(sess.DB, sess.Vault, id); err != nil {
			return err
		}
	}
	if s.outbox != nil {
		s.outbox.WakeAccount(sess.DB, id)
	}
	return s.syncer.ReconnectSync(id)
}
