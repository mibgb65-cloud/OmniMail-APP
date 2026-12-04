package jmap

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

const FastmailSessionURL = mailproto.FastmailSessionURL

func DiscoverSessionURL(ctx context.Context, httpClient *http.Client, email, explicitURL string) (string, error) {
	if explicitURL != "" {
		u, err := parseEndpoint(explicitURL)
		if err != nil {
			return "", err
		}
		return u.String(), nil
	}
	_, domain, ok := strings.Cut(email, "@")
	if !ok || domain == "" || strings.ContainsAny(domain, "/\\@:%?#[]") {
		return "", apperr.New(apperr.CodeJMAPDiscoveryFailed, "无法从邮箱地址识别 JMAP 服务器域名")
	}
	if endpoint := FastmailEndpoint(email); endpoint != "" {
		return endpoint, nil
	}
	return discoverWellKnown(ctx, httpClient, (&url.URL{Scheme: "https", Host: domain, Path: "/.well-known/jmap"}).String())
}

func discoverWellKnown(ctx context.Context, client *http.Client, endpoint string) (string, error) {
	// 允许邮箱域名委托给其他 HTTPS 服务，但在完成委托前不发送凭据。
	safeClient := *client
	safeClient.CheckRedirect = checkRedirect
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	res, err := request(ctx, &safeClient, http.MethodGet, endpoint, "", "application/json", nil, nil)
	if err != nil {
		if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
			return "", err
		}
		return "", apperr.Wrap(apperr.CodeJMAPDiscoveryFailed, "无法自动发现 JMAP Session，请检查域名或手动填写端点", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || (res.StatusCode > 299 && res.StatusCode != 401 && res.StatusCode != 403) {
		return "", apperr.New(apperr.CodeJMAPDiscoveryFailed, "邮箱域名未提供 JMAP Session，请手动填写端点")
	}
	return res.Request.URL.String(), nil
}

func FastmailEndpoint(email string) string {
	_, domain, _ := strings.Cut(strings.ToLower(email), "@")
	if mailproto.IsFastmailDomain(domain) {
		return FastmailSessionURL
	}
	return ""
}

func fetchSession(ctx context.Context, client *http.Client, sessionURL string, cfg Config) (Session, *url.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	var session Session
	res, err := request(ctx, client, http.MethodGet, sessionURL, "", "application/json", &cfg, nil)
	if err != nil {
		return session, nil, err
	}
	defer res.Body.Close()
	if err := decodeJSON(res, 1<<20, &session); err != nil {
		return session, nil, err
	}
	mailID := session.PrimaryAccounts[Mail]
	if mailID == "" || session.Capabilities[Core] == nil || session.Capabilities[Mail] == nil ||
		session.Accounts[mailID].AccountCapabilities[Mail] == nil {
		return session, nil, apperr.New(apperr.CodeJMAPCapabilityMissing, "服务器未提供 JMAP Mail 能力或默认邮箱")
	}
	return session, res.Request.URL, nil
}
