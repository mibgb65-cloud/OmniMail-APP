package oauth

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

type FlowOptions struct {
	LoginHint        string
	ConfirmedMailbox string
}

func tokenEndpointHostPort(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Hostname() == "" {
		return ""
	}
	if p := u.Port(); p != "" {
		return net.JoinHostPort(u.Hostname(), p)
	}
	if strings.EqualFold(u.Scheme, "http") {
		return net.JoinHostPort(u.Hostname(), "80")
	}
	return net.JoinHostPort(u.Hostname(), "443")
}

const (
	outlookAuthURL  = "https://login.microsoftonline.com/common/oauth2/v2.0/authorize"
	outlookTokenURL = "https://login.microsoftonline.com/common/oauth2/v2.0/token"

	OutlookScopeIMAP = "https://outlook.office.com/IMAP.AccessAsUser.All"
	OutlookScopeSMTP = "https://outlook.office.com/SMTP.Send"
)

func callbackRouteForProvider(provider string) string {
	if provider == "outlook" {
		return "/"
	}
	return "/oauth/callback"
}

func redirectURIForProvider(provider string, port int) string {
	if provider == "outlook" {
		return fmt.Sprintf("http://localhost:%d", port)
	}
	return fmt.Sprintf("http://127.0.0.1:%d/oauth/callback", port)
}

func expectedHostForProvider(provider string, port int) string {
	if provider == "outlook" {
		return fmt.Sprintf("localhost:%d", port)
	}
	return fmt.Sprintf("127.0.0.1:%d", port)
}

func buildAuthCodeURL(cfg *oauth2.Config, provider, state, verifier, mailboxHint string) string {
	if provider == "outlook" {
		opts := []oauth2.AuthCodeOption{
			oauth2.S256ChallengeOption(verifier),
			oauth2.SetAuthURLParam("response_mode", "query"),
			oauth2.SetAuthURLParam("prompt", "select_account"),
			oauth2.SetAuthURLParam("scope", strings.Join(cfg.Scopes, " ")+" "+OutlookGraphSendScope),
		}
		if mailboxHint != "" {
			opts = append(opts, oauth2.SetAuthURLParam("login_hint", mailboxHint))
		}
		return cfg.AuthCodeURL(state, opts...)
	}
	opts := []oauth2.AuthCodeOption{
		oauth2.AccessTypeOffline,
		oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "consent"),
	}
	if mailboxHint != "" {
		opts = append(opts, oauth2.SetAuthURLParam("login_hint", mailboxHint))
	}
	return cfg.AuthCodeURL(state, opts...)
}

func exchangeAuthCode(ctx context.Context, cfg *oauth2.Config, provider, code, verifier string) (*oauth2.Token, error) {
	opts := []oauth2.AuthCodeOption{oauth2.VerifierOption(verifier)}
	if provider == "outlook" {
		// 收件令牌必须用于 Exchange，不能将另一个资源 Graph 的权限带入本次兑换。
		opts = append(opts, oauth2.SetAuthURLParam("scope", strings.Join(cfg.Scopes, " ")))
	}
	return cfg.Exchange(ctx, code, opts...)
}

func constantTimeStateMatch(got, expected string) bool {
	if len(got) == 0 || len(got) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(expected)) == 1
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

func validateCallbackHTTPRequest(r *http.Request, wantPath, wantHost string) (int, string) {
	if r.Method != http.MethodGet {
		return http.StatusMethodNotAllowed, "仅接受浏览器 GET 授权回调请求"
	}
	if r.URL.Path != wantPath {
		return http.StatusNotFound, "未知的本地授权回调路径"
	}
	if !strings.EqualFold(strings.TrimSpace(r.Host), wantHost) {
		return http.StatusBadRequest, "回调请求 Host 与预期本地环回地址不匹配"
	}
	return 0, ""
}

func hasScopeToken(grantedScope, needleLower string) bool {
	for _, f := range strings.Fields(grantedScope) {
		if strings.Contains(strings.ToLower(f), needleLower) {
			return true
		}
	}
	return false
}

func missingScopeAdvice(provider string, missingSMTP bool) string {
	if provider == "outlook" {
		if missingSMTP {
			return "未授予 Outlook / Microsoft 365 发信权限（SMTP.Send）：请在浏览器微软授权页完整同意邮件读写与发送范围后重试（Microsoft No-grant SMTP.Send）。"
		}
		return "未授予 Outlook / Microsoft 365 邮件访问权限（IMAP.AccessAsUser.All）：请在浏览器微软授权页同意邮件访问权限后重试（Microsoft No-grant IMAP.AccessAsUser.All）。"
	}
	return "未授予 Gmail 邮件访问权限：请在浏览器授权页勾选「查看、撰写、发送电子邮件」复选框（并确认 Google Cloud 已启用 Gmail API）后重试（Gmail scope missing）。"
}

func validateExchangedToken(provider string, tok *oauth2.Token, queryScope string) string {
	if tok == nil || strings.TrimSpace(tok.AccessToken) == "" {
		return "授权服务未返回有效的访问令牌，请重新发起浏览器登录。"
	}
	if strings.TrimSpace(tok.RefreshToken) == "" {
		if provider == "outlook" {
			return "未获取到 Outlook 离线刷新令牌（offline_access），请在浏览器重新完成微软账号授权。"
		}
		return "未获取到离线刷新令牌（refresh_token），请在浏览器重新授权并确认同意离线访问。"
	}
	granted, _ := tok.Extra("scope").(string)
	if strings.TrimSpace(granted) == "" {
		granted = queryScope
	}
	granted = strings.TrimSpace(granted)
	if provider == "gmail" && granted != "" {
		for _, f := range strings.Fields(granted) {
			if strings.EqualFold(f, "https://mail.google.com/") {
				return ""
			}
		}
		return missingScopeAdvice("gmail", false)
	}
	if provider == "outlook" {
		if granted == "" || !hasScopeToken(granted, "imap.accessasuser.all") {
			return missingScopeAdvice("outlook", false)
		}
		if !hasScopeToken(granted, "smtp.send") {
			return missingScopeAdvice("outlook", true)
		}
	}
	return ""
}
