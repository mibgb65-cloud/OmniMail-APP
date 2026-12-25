package oauth

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/oauth2"

	"omnimail/internal/apperr"
	"omnimail/internal/sysproxy"
)

func (m *Manager) scheduleGracefulStop(flowID string) {
	go func() {
		time.Sleep(1500 * time.Millisecond)
		_ = m.CancelFlow(flowID)
	}()
}

func (m *Manager) StartFlow(provider, customClientID string, onComplete func(res CompletedOAuth, err error)) (FlowStartResult, error) {
	return m.StartFlowWithProgress(provider, customClientID, "", nil, onComplete)
}

func (m *Manager) StartFlowWithProgress(provider, customClientID, mailboxHint string, onProgress func(flowID, phase string), onComplete func(res CompletedOAuth, err error)) (FlowStartResult, error) {
	return m.StartFlowWithContext(context.Background(), provider, customClientID, mailboxHint, onProgress, onComplete)
}

func (m *Manager) StartFlowWithContext(parent context.Context, provider, customClientID, mailboxHint string, onProgress func(flowID, phase string), onComplete func(res CompletedOAuth, err error)) (FlowStartResult, error) {
	return m.StartFlowWithOptions(parent, provider, customClientID, FlowOptions{LoginHint: mailboxHint, ConfirmedMailbox: mailboxHint}, onProgress, onComplete)
}

func (m *Manager) StartFlowWithOptions(
	parent context.Context, provider, customClientID string, opts FlowOptions,
	onProgress func(flowID, phase string),
	onComplete func(res CompletedOAuth, err error),
) (FlowStartResult, error) {
	var mailbox string
	loginHint := strings.TrimSpace(opts.LoginHint)
	if provider == "outlook" && opts.ConfirmedMailbox != "" {
		hint, err := normalizeOutlookMailboxHint(provider, opts.ConfirmedMailbox)
		if err != nil {
			return FlowStartResult{}, err
		}
		mailbox, loginHint = hint, hint
	}
	clientID := ResolveClientID(provider, customClientID)
	if clientID == "" {
		return FlowStartResult{}, apperr.New(apperr.CodeInvalidInput, missingClientIDAdvice(provider))
	}
	m.cancelProviderFlows(provider)
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return FlowStartResult{}, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	redirectURI := redirectURIForProvider(provider, port)
	oauthCfg, err := buildOAuthConfig(provider, clientID, redirectURI)
	if err != nil {
		_ = ln.Close()
		return FlowStartResult{}, err
	}
	if mailbox != "" {
		// 复用旧版邮箱接入方式；仅请求邮件权限，邮箱访问由后续 IMAP/SMTP 核验。
		oauthCfg.Scopes = outlookMailScopes()
	}
	m.mu.Lock()
	if ep, ok := m.endpointOverride[provider]; ok {
		oauthCfg.Endpoint = ep
	}
	m.mu.Unlock()
	if err := sysproxy.PreflightAccountProxy(parent, sysproxy.ContextAccountProxy(parent), tokenEndpointHostPort(oauthCfg.Endpoint.TokenURL)); err != nil {
		_ = ln.Close()
		return FlowStartResult{}, err
	}

	flowID, err := randomHex(12)
	if err != nil {
		_ = ln.Close()
		return FlowStartResult{}, err
	}
	state, err := randomHex(32)
	if err != nil {
		_ = ln.Close()
		return FlowStartResult{}, err
	}
	verifier := oauth2.GenerateVerifier()
	authURL := buildAuthCodeURL(oauthCfg, provider, state, verifier, loginHint)

	ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
	cbRoute := callbackRouteForProvider(provider)
	wantHost := expectedHostForProvider(provider, port)
	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	pf := &pendingFlow{id: flowID, provider: provider, server: srv, listener: ln, cancel: cancel}

	m.mu.Lock()
	stale := m.evictProviderFlowsLocked(provider)
	m.flows[flowID] = pf
	m.mu.Unlock()
	for _, old := range stale {
		stopPendingFlow(old)
	}

	var handled atomic.Bool
	mux.HandleFunc(cbRoute, func(w http.ResponseWriter, r *http.Request) {
		if codeStatus, rejectMsg := validateCallbackHTTPRequest(r, cbRoute, wantHost); codeStatus != 0 {
			writeCallbackPage(w, codeStatus, false, rejectMsg)
			return
		}
		if !handled.CompareAndSwap(false, true) {
			writeCallbackPage(w, http.StatusOK, true, "正在处理授权结果，请直接返回 OmniMail 查看。")
			return
		}
		defer m.scheduleGracefulStop(flowID)

		q := r.URL.Query()
		if !constantTimeStateMatch(q.Get("state"), state) {
			writeCallbackPage(w, http.StatusBadRequest, false, "安全校验未通过，已中止本次授权。")
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, "安全校验未通过"))
			return
		}
		if errParam := q.Get("error"); errParam != "" {
			writeCallbackPage(w, http.StatusOK, false, "你已取消或未完成浏览器授权，请返回 OmniMail 重试。")
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, "浏览器授权未完成"))
			return
		}
		if provider == "gmail" {
			if qs := strings.TrimSpace(q.Get("scope")); qs != "" && !hasScopeToken(qs, "https://mail.google.com/") {
				msg := missingScopeAdvice("gmail", false)
				writeCallbackPage(w, http.StatusOK, false, msg)
				go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, msg))
				return
			}
		}

		code := strings.TrimSpace(q.Get("code"))
		if code == "" {
			writeCallbackPage(w, http.StatusBadRequest, false, "未收到授权凭据，请返回 OmniMail 重新发起登录。")
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, "未收到授权凭据"))
			return
		}
		if onProgress != nil {
			go onProgress(flowID, "exchanging")
		}
		client := sysproxy.NewHTTPClientForContext(ctx, 25*time.Second)
		defer client.CloseIdleConnections()
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		exCtx := context.WithValue(ctx, oauth2.HTTPClient, client)
		exCtx, exCancel := context.WithTimeout(exCtx, 25*time.Second)
		defer exCancel()

		tok, exErr := exchangeAuthCode(exCtx, oauthCfg, provider, code, verifier)
		if exErr != nil {
			writeCallbackPage(w, http.StatusOK, false, "换取访问令牌失败，请检查网络连接或系统代理后返回 OmniMail 重试。")
			code := apperr.CodeAuthExpired
			if apperr.CodeOf(exErr) == apperr.CodeProxyUnreachable {
				code = apperr.CodeProxyUnreachable
			}
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(code, "换取访问令牌失败，请检查网络连接或系统代理后重试"))
			return
		}
		if scopeErr := validateExchangedToken(provider, tok, q.Get("scope")); scopeErr != "" {
			writeCallbackPage(w, http.StatusOK, false, scopeErr)
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, scopeErr))
			return
		}

		email := mailbox
		var disp, tenantID string
		if idTok, ok := tok.Extra("id_token").(string); ok {
			claimEmail, claimDisp, claimTenant := parseIDTokenClaimsForProvider(provider, idTok)
			disp, tenantID = claimDisp, claimTenant
			if email == "" {
				email = claimEmail
			}
		}
		grantedScope, _ := tok.Extra("scope").(string)
		writeCallbackPage(w, http.StatusOK, true, "授权凭据已接收，正在验证邮箱连接，你可以关闭此页面并返回 OmniMail。")
		go onComplete(CompletedOAuth{
			FlowID: flowID, Provider: provider, Email: email, DisplayName: disp, TenantID: tenantID,
			Token: StoredToken{
				Provider: provider, ClientID: clientID, AccessToken: tok.AccessToken,
				RefreshToken: tok.RefreshToken, Scope: strings.TrimSpace(grantedScope), ExpiryUnixMs: tok.Expiry.UnixMilli(),
			},
		}, nil)
	})

	go func() { <-ctx.Done(); _ = m.CancelFlow(flowID) }()
	go func() { _ = srv.Serve(ln) }()

	return FlowStartResult{FlowID: flowID, AuthURL: authURL, ExpiresAt: time.Now().Add(5 * time.Minute).UnixMilli()}, nil
}
