package services

import (
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/sysproxy"
)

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
	confirm := provider == "outlook" && strings.TrimSpace(mailboxHint) != ""
	return s.StartOAuthFlowWithOptions(provider, mailboxHint, "", nil, confirm)
}

func (s *AccountService) StartOAuthFlowWithProxy(provider, mailboxHint, accountID string, draft *config.AccountProxy) (oauth.FlowStartResult, error) {
	return s.StartOAuthFlowWithOptions(provider, mailboxHint, accountID, draft, false)
}

func (s *AccountService) StartOAuthFlowWithOptions(
	provider, mailboxHint, accountID string, draft *config.AccountProxy, confirmMailbox bool,
) (oauth.FlowStartResult, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return oauth.FlowStartResult{}, err
	}
	explicitDraft := draft != nil
	accountID, expectedEmail, p, err := oauthProxyTargetWithVault(sess.DB, sess.Vault, provider, mailboxHint, accountID, draft)
	if err != nil {
		return oauth.FlowStartResult{}, err
	}
	flowCtx := sysproxy.WithAccountProxy(sess.Ctx, p)
	if accountID != "" && !explicitDraft {
		route, rErr := accounts.AccountRoute(sess.DB, accountID)
		if rErr != nil {
			return oauth.FlowStartResult{}, rErr
		}
		flowCtx = sysproxy.WithAccountProxy(sysproxy.WithRoute(sess.Ctx, route), p)
	}
	originProfileID := sess.Meta.ID
	settings, _ := s.mgr.GetAppSettings()
	customClientID := settings.OAuthGoogleClientID
	if provider == "outlook" {
		customClientID = settings.OAuthOutlookClientID
	}
	opts := oauth.FlowOptions{LoginHint: expectedEmail}
	if confirmMailbox && provider == "outlook" {
		opts.ConfirmedMailbox = strings.TrimSpace(mailboxHint)
	}
	onProgress := func(flowID, phase string) {
		s.emitOAuthProgress(flowID, provider, phase, "", "")
	}

	res, err := s.oauthMgr.StartFlowWithOptions(flowCtx, provider, customClientID, opts, onProgress, func(done oauth.CompletedOAuth, flowErr error) {
		if flowErr != nil {
			phase, action := "browser_auth", ""
			if apperr.CodeOf(flowErr) == apperr.CodeInvalidInput {
				phase, action = "config", "configure_client_id"
			}
			if apperr.CodeOf(flowErr) == apperr.CodeProxyUnreachable {
				action = "configure_proxy"
			}
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false,
				FailurePhase: phase, ActionKind: action,
				ErrorCode: apperr.CodeOf(flowErr), ErrorMessage: apperr.MessageOf(flowErr, "浏览器授权失败，请重试"),
			})
			return
		}
		preset := mailproto.PresetByID(provider)
		email := strings.TrimSpace(done.Email)
		if email == "" {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false, DisplayName: done.DisplayName,
				FailurePhase: "browser_auth", ErrorCode: apperr.CodeAuthExpired, ErrorMessage: "未能从登录授权信息中获取邮箱地址",
			})
			return
		}
		curSess, sErr := s.mgr.ActiveSession()
		if sErr != nil || curSess != sess || curSess.Meta.ID != originProfileID {
			code := apperr.CodeAuthExpired
			if sErr != nil {
				code = apperr.CodeOf(sErr)
			}
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false, Email: email, DisplayName: done.DisplayName,
				FailurePhase: "vault", ErrorCode: code, ErrorMessage: "授权期间工作空间已切换或锁定，已取消添加账户",
			})
			return
		}
		if (expectedEmail != "" && !sameOAuthMailbox(provider, expectedEmail, email)) ||
			!verifyOAuthProxyTargetForFlow(curSess.DB, provider, email, accountID, p, explicitDraft) {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, FailurePhase: "probe", ErrorCode: apperr.CodeInvalidInput,
				ErrorMessage: "登录的邮箱地址与当前账户或代理设置不一致，请从对应账户重新授权",
			})
			return
		}
		s.emitOAuthProgress(done.FlowID, provider, "verifying", email, done.DisplayName)

		probe, smtpHost, smtpDisabled := probeOAuthMailConnection(flowCtx, done, email, preset)
		if !probe.OK && !smtpDisabled {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false, Email: email, DisplayName: done.DisplayName,
				FailurePhase: "probe", ActionKind: classifyOAuthProbeAction(done, email, probe),
				Report: &probe, ErrorCode: probe.ErrorCode, ErrorMessage: probe.Summary,
			})
			return
		}
		sendMode := accounts.SendGmailAPI
		if probe.ResolvedSendMode != string(accounts.SendGmailAPI) {
			sendMode = s.resolveOutlookSendModeForContext(flowCtx, smtpDisabled, &done.Token)
		}
		smtpPort, smtpSecurity := preset.DefaultSmtpPort, preset.DefaultSmtpSecurity
		if probe.ResolvedSMTPPort != 0 {
			smtpPort, smtpSecurity = probe.ResolvedSMTPPort, probe.ResolvedSMTPSecurity
		}
		curSess, sErr = s.mgr.ActiveSession()
		if sErr != nil || curSess != sess || curSess.Meta.ID != originProfileID {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false, Email: email, DisplayName: done.DisplayName,
				FailurePhase: "vault", ErrorCode: apperr.CodeAuthExpired, ErrorMessage: "授权期间工作空间已切换或锁定，已取消添加账户",
			})
			return
		}
		var proxyPtr *config.AccountProxy
		if accountID == "" || explicitDraft {
			proxyPtr = &p
		}
		saved, existed, saveErr := accounts.UpsertOAuthAccount(curSess.DB, curSess.Vault, accounts.ConnectRequest{
			Proxy: proxyPtr, Name: done.DisplayName, Email: email, Provider: provider,
			AuthMode: "oauth", SenderName: done.DisplayName, SkipProbe: true,
			ImapHost: preset.DefaultImapHost, ImapPort: preset.DefaultImapPort, ImapSecurity: preset.DefaultImapSecurity,
			SmtpHost: smtpHost, SmtpPort: smtpPort, SmtpSecurity: smtpSecurity,
		}, sendMode)
		if saveErr != nil {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false, Email: email, DisplayName: done.DisplayName,
				FailurePhase: "vault", ErrorCode: apperr.CodeOf(saveErr), ErrorMessage: apperr.MessageOf(saveErr, "保存账户失败，请稍后重试"),
			})
			return
		}
		if vaultErr := s.tokenMgr.StoreToken(curSess.Vault, saved.ID, done.Token); vaultErr != nil {
			s.emitOAuthResult(events.AccountOAuthResultPayload{
				FlowID: done.FlowID, Provider: provider, OK: false, Email: email, DisplayName: done.DisplayName,
				FailurePhase: "vault", ErrorCode: apperr.CodeInternal, ErrorMessage: "保存授权凭据失败，请检查本地存储权限后重试",
			})
			return
		}
		saved.HasCredential = true
		if s.outbox != nil {
			s.outbox.WakeAccount(curSess.DB, saved.ID)
		}
		if s.syncer != nil {
			if existed {
				s.syncer.StopAccount(saved.ID)
			}
			s.syncer.StartAccount(saved.ID)
		}
		if s.bus != nil && existed {
			s.bus.Emit(events.AccountStatus, events.AccountStatusPayload{AccountID: saved.ID, Status: "connected", LastError: ""})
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
