package oauth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/oauth2"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

func hasRequiredMailScope(provider, grantedScope string) bool {
	s := strings.TrimSpace(grantedScope)
	if s == "" {
		return true
	}
	fields := strings.Fields(s)
	if provider == "gmail" {
		for _, f := range fields {
			if strings.EqualFold(f, "https://mail.google.com/") {
				return true
			}
		}
		return false
	}
	if provider == "outlook" {
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), "imap.accessasuser.all") {
				return true
			}
		}
		return false
	}
	return true
}

func writeCallbackPage(w http.ResponseWriter, status int, ok bool, detail string) {
	body := []byte(callbackHTML(ok, detail))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "close")
	w.WriteHeader(status)
	_, _ = w.Write(body)
	if fl, hasFlush := w.(http.Flusher); hasFlush {
		fl.Flush()
	}
}

func (m *Manager) scheduleGracefulStop(flowID string) {
	go func() {
		time.Sleep(1500 * time.Millisecond)
		_ = m.CancelFlow(flowID)
	}()
}

func (m *Manager) StartFlow(
	provider, customClientID string,
	onComplete func(res CompletedOAuth, err error),
) (FlowStartResult, error) {
	clientID := ResolveClientID(provider, customClientID)
	if clientID == "" {
		return FlowStartResult{}, apperr.New(
			apperr.CodeInvalidInput,
			"当前开源构建未预置 OAuth Client ID，可在设置中填入自建 Client ID，或改用「16 位应用专用密码」直接连接",
		)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return FlowStartResult{}, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/oauth/callback", port)
	oauthCfg, err := buildOAuthConfig(provider, clientID, redirectURI)
	if err != nil {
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
	authURL := oauthCfg.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "consent"),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	pf := &pendingFlow{id: flowID, server: srv, listener: ln, cancel: cancel}

	m.mu.Lock()
	m.flows[flowID] = pf
	m.mu.Unlock()

	var handled atomic.Bool
	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		if !handled.CompareAndSwap(false, true) {
			writeCallbackPage(w, http.StatusOK, true, "该授权回调正在处理中，请直接回到 OmniMail 客户端查看结果。")
			return
		}
		defer m.scheduleGracefulStop(flowID)

		q := r.URL.Query()
		if q.Get("state") != state {
			writeCallbackPage(w, http.StatusBadRequest, false, "安全校验参数 state 不匹配，已中止本次授权。")
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, "OAuth state 校验不匹配"))
			return
		}
		if errParam := q.Get("error"); errParam != "" {
			writeCallbackPage(w, http.StatusOK, false, "您已取消或未完成浏览器授权，请返回 OmniMail 重试。")
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, "浏览器授权未完成: "+errParam))
			return
		}
		if !hasRequiredMailScope(provider, q.Get("scope")) {
			msg := "未授予 Gmail 邮件访问权限：请在浏览器授权页勾选「查看、撰写、发送电子邮件」复选框（并确认 Google Cloud 已启用 Gmail API）后重试。"
			writeCallbackPage(w, http.StatusOK, false, msg)
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, msg))
			return
		}

		code := strings.TrimSpace(q.Get("code"))
		exCtx := context.WithValue(context.Background(), oauth2.HTTPClient, sysproxy.NewHTTPClient(25*time.Second))
		exCtx, exCancel := context.WithTimeout(exCtx, 25*time.Second)
		defer exCancel()

		tok, exErr := oauthCfg.Exchange(exCtx, code, oauth2.VerifierOption(verifier))
		if exErr != nil {
			writeCallbackPage(w, http.StatusOK, false, "换取访问令牌失败，请检查网络连接或系统代理后返回 OmniMail 重试。")
			go onComplete(CompletedOAuth{FlowID: flowID, Provider: provider}, apperr.New(apperr.CodeAuthExpired, "换取访问令牌失败: "+security.RedactSensitive(exErr.Error())))
			return
		}
		var email, disp string
		if idTok, ok := tok.Extra("id_token").(string); ok {
			email, disp = parseIDTokenClaims(idTok)
		}
		writeCallbackPage(w, http.StatusOK, true, "授权凭证已接收，正在连接邮箱服务器验证，您可以关闭此页面并回到 OmniMail。")
		go onComplete(CompletedOAuth{
			FlowID: flowID, Provider: provider, Email: email, DisplayName: disp,
			Token: StoredToken{
				Provider: provider, ClientID: clientID, AccessToken: tok.AccessToken,
				RefreshToken: tok.RefreshToken, ExpiryUnixMs: tok.Expiry.UnixMilli(),
			},
		}, nil)
	})

	go func() {
		<-ctx.Done()
		_ = m.CancelFlow(flowID)
	}()
	go func() {
		_ = srv.Serve(ln)
	}()

	return FlowStartResult{
		FlowID:    flowID,
		AuthURL:   authURL,
		ExpiresAt: time.Now().Add(5 * time.Minute).UnixMilli(),
	}, nil
}

func (m *Manager) CancelFlow(flowID string) error {
	m.mu.Lock()
	pf, ok := m.flows[flowID]
	if ok {
		delete(m.flows, flowID)
	}
	m.mu.Unlock()
	if !ok {
		return nil
	}
	pf.cancel()
	shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pf.server.Shutdown(shutCtx); err != nil {
		_ = pf.listener.Close()
		_ = pf.server.Close()
	}
	return nil
}
