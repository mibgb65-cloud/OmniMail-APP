package services

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func createMailAccount(sess *profilemgr.Session, req accounts.ConnectRequest) (accounts.EmailAccountDTO, error) {
	if err := ensureNewMailAddress(sess, req.Email); err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	p, err := accounts.ResolveDraftProxy(sess.DB, sess.Vault, "", req.Proxy)
	if err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	req.Proxy = &p
	if accounts.IsJMAPRequest(req) {
		return createJMAPAccount(sess, req)
	}
	if req.Protocol != "" && req.Protocol != "imap" {
		return accounts.EmailAccountDTO{}, invalidAccountProtocol()
	}
	if !req.SkipProbe {
		ctx, cancel := context.WithTimeout(sess.Ctx, 35*time.Second)
		report := mailproto.TestConnection(ctx, buildEndpointFromConnect(req))
		cancel()
		if !report.OK {
			code := report.ErrorCode
			if code == "" {
				code = apperr.CodeConnFailed
			}
			return accounts.EmailAccountDTO{}, apperr.New(code, report.Summary)
		}
		if report.ResolvedSMTPPort != 0 {
			req.SmtpPort, req.SmtpSecurity = report.ResolvedSMTPPort, report.ResolvedSMTPSecurity
		}
	}
	return accounts.Create(sess.DB, sess.Vault, req)
}

func ensureNewMailAddress(sess *profilemgr.Session, email string) error {
	_, exists, err := accounts.FindByEmail(sess.DB, nil, email)
	if err == nil && exists {
		return apperr.New(apperr.CodeInvalidInput, "该邮箱已添加，请在账户详情中修改或测试代理")
	}
	return err
}

func buildEndpointFromConnect(req accounts.ConnectRequest) mailproto.EndpointConfig {
	p := config.AccountProxy{}
	if req.Proxy != nil {
		p = *req.Proxy
	}
	preset := mailproto.PresetByID(req.Provider)
	if req.Provider == "" {
		preset = mailproto.ResolveProviderForProxy(req.Email, p)
	}
	imapHost := strings.TrimSpace(req.ImapHost)
	if imapHost == "" {
		imapHost = preset.DefaultImapHost
	}
	imapPort := req.ImapPort
	if imapPort <= 0 {
		imapPort = preset.DefaultImapPort
	}
	imapSec := strings.TrimSpace(req.ImapSecurity)
	if imapSec == "" {
		imapSec = preset.DefaultImapSecurity
	}
	smtpHost := strings.TrimSpace(req.SmtpHost)
	if smtpHost == "" {
		if preset.ID == "outlook" {
			smtpHost = mailproto.ResolveOutlookSMTPHost(req.Email)
		} else {
			smtpHost = preset.DefaultSmtpHost
		}
	}
	smtpPort := req.SmtpPort
	if smtpPort <= 0 {
		smtpPort = preset.DefaultSmtpPort
	}
	smtpSec := strings.TrimSpace(req.SmtpSecurity)
	if smtpSec == "" {
		smtpSec = preset.DefaultSmtpSecurity
	}
	authMode := strings.TrimSpace(req.AuthMode)
	if authMode == "" {
		authMode = preset.AuthMode
	}
	return mailproto.EndpointConfig{
		Proxy:    p,
		Provider: preset.ID, Email: req.Email, Username: req.Username,
		AuthMode: authMode, Secret: req.Secret,
		ImapHost: imapHost, ImapPort: imapPort, ImapSecurity: imapSec,
		SmtpHost: smtpHost, SmtpPort: smtpPort, SmtpSecurity: smtpSec,
		CertFingerprint: req.CertFingerprint,
	}
}
