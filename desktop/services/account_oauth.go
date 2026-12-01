package services

import (
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
)

func buildEndpointFromConnect(req accounts.ConnectRequest) mailproto.EndpointConfig {
	preset := mailproto.PresetByID(req.Provider)
	if req.Provider == "" {
		preset = mailproto.ResolveProviderByEmail(req.Email)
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
		Provider: preset.ID, Email: req.Email, Username: req.Username,
		AuthMode: authMode, Secret: req.Secret,
		ImapHost: imapHost, ImapPort: imapPort, ImapSecurity: imapSec,
		SmtpHost: smtpHost, SmtpPort: smtpPort, SmtpSecurity: smtpSec,
		CertFingerprint: req.CertFingerprint,
	}
}

func (s *AccountService) emitOAuthProgress(flowID, provider, phase, email, displayName string) {
	if s.bus != nil {
		s.bus.Emit(events.AccountOAuthProgress, events.AccountOAuthProgressPayload{
			FlowID: flowID, Provider: provider, Phase: phase, Email: email, DisplayName: displayName,
		})
	}
}

func (s *AccountService) emitOAuthResult(payload events.AccountOAuthResultPayload) {
	if s.bus != nil {
		s.bus.Emit(events.AccountOAuthResult, payload)
	}
}

func (s *AccountService) StartOAuthFlow(provider, mailboxHint string) (oauth.FlowStartResult, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return oauth.FlowStartResult{}, err
	}
	originProfileID := sess.Meta.ID
	settings, _ := s.mgr.GetAppSettings()
	customClientID := settings.OAuthGoogleClientID
	if provider == "outlook" {
		customClientID = settings.OAuthOutlookClientID
	}

	onProgress := func(flowID, phase string) {
		s.emitOAuthProgress(flowID, provider, phase, "", "")
	}

	res, err := s.oauthMgr.StartFlowWithProgress(provider, customClientID, mailboxHint, onProgress, func(done oauth.CompletedOAuth, flowErr error) {
		if flowErr != nil {
			phase, action := "browser_auth", ""
			if apperr.CodeOf(flowErr) == apperr.CodeInvalidInput {
				phase, action = "config", "configure_client_id"
			}
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false,
				FailurePhase: phase, ActionKind: action,
				ErrorCode: apperr.CodeOf(flowErr), ErrorMessage: flowErr.Error(),
			})
			return
		}
		preset := mailproto.PresetByID(provider)
		email := strings.TrimSpace(done.Email)
		if email == "" {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false,
				DisplayName: done.DisplayName, FailurePhase: "browser_auth",
				ErrorCode: apperr.CodeAuthExpired, ErrorMessage: "未能从 OAuth ID Token 解析出邮箱地址",
			})
			return
		}
		s.emitOAuthProgress(done.FlowID, provider, "verifying", email, done.DisplayName)

		probe, smtpHost, smtpDisabled := probeOAuthMailConnection(sess.Ctx, done, email, preset)
		if !probe.OK && !smtpDisabled {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false,
				Email: email, DisplayName: done.DisplayName,
				FailurePhase: "probe", ActionKind: classifyOAuthProbeAction(done, email, probe),
				Report: &probe, ErrorCode: probe.ErrorCode, ErrorMessage: probe.Summary,
			})
			return
		}
		sendMode := accounts.SendGmailAPI
		if probe.ResolvedSendMode != string(accounts.SendGmailAPI) {
			sendMode = s.resolveOutlookSendMode(smtpDisabled, &done.Token)
		}
		smtpPort, smtpSecurity := preset.DefaultSmtpPort, preset.DefaultSmtpSecurity
		if probe.ResolvedSMTPPort != 0 {
			smtpPort, smtpSecurity = probe.ResolvedSMTPPort, probe.ResolvedSMTPSecurity
		}

		curSess, sErr := s.mgr.ActiveSession()
		if sErr != nil || curSess != sess || curSess.Meta.ID != originProfileID {
			code := apperr.CodeAuthExpired
			if sErr != nil {
				code = apperr.CodeOf(sErr)
			}
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false,
				Email: email, DisplayName: done.DisplayName, FailurePhase: "vault",
				ErrorCode: code, ErrorMessage: "授权期间本地工作空间已切换或锁定，已中止写入账户",
			})
			return
		}

		saved, existed, saveErr := accounts.UpsertOAuthAccount(curSess.DB, curSess.Vault, accounts.ConnectRequest{
			Name: done.DisplayName, Email: email, Provider: provider,
			AuthMode: "oauth", SenderName: done.DisplayName, SkipProbe: true,
			ImapHost: preset.DefaultImapHost, ImapPort: preset.DefaultImapPort, ImapSecurity: preset.DefaultImapSecurity,
			SmtpHost: smtpHost, SmtpPort: smtpPort, SmtpSecurity: smtpSecurity,
		}, sendMode)
		if saveErr != nil {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false,
				Email: email, DisplayName: done.DisplayName, FailurePhase: "vault",
				ErrorCode: apperr.CodeOf(saveErr), ErrorMessage: saveErr.Error(),
			})
			return
		}
		if vaultErr := s.tokenMgr.StoreToken(curSess.Vault, saved.ID, done.Token); vaultErr != nil {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false,
				Email: email, DisplayName: done.DisplayName, FailurePhase: "vault",
				ErrorCode: apperr.CodeInternal, ErrorMessage: "写入本地加密凭据盒失败: " + vaultErr.Error(),
			})
			return
		}
		saved.HasCredential = true
		if s.syncer != nil {
			if existed {
				s.syncer.StopAccount(saved.ID)
			}
			s.syncer.StartAccount(saved.ID)
		}
		if s.bus != nil && existed {
			s.bus.Emit(events.AccountStatus, events.AccountStatusPayload{
				AccountID: saved.ID, Status: "connected", LastError: "",
			})
		}
		s.emitOAuthResult(events.AccountOAuthResultPayload{
			FlowID: done.FlowID, Provider: provider, OK: true,
			Email: saved.Email, DisplayName: saved.Name, Account: saved,
		})
	})
	if err != nil {
		return oauth.FlowStartResult{}, err
	}
	if s.app != nil && res.AuthURL != "" {
		_ = s.app.Browser.OpenURL(res.AuthURL)
	}
	return res, nil
}

func (s *AccountService) CancelOAuthFlow(flowID string) error {
	return s.oauthMgr.CancelFlow(strings.TrimSpace(flowID))
}
