package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

type TokenManager struct {
	sf               singleflight.Group
	mu               sync.RWMutex
	refreshLocks     [64]sync.Mutex
	endpointOverride map[string]oauth2.Endpoint
}

func NewTokenManager() *TokenManager {
	return &TokenManager{}
}

func VaultOAuthKey(accountID string) string {
	return "account:" + accountID + ":oauth_token"
}

func SaveTokenToVault(vault *security.Vault, accountID string, tok StoredToken) error {
	raw, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	defer func() {
		for i := range raw {
			raw[i] = 0
		}
	}()
	return vault.Set(VaultOAuthKey(accountID), string(raw))
}

func isOAuthReauthRequiredError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, token := range []string{
		"invalid_grant",
		"interaction_required",
		"consent_required",
		"login_required",
		"invalid_client",
		"unauthorized_client",
	} {
		if strings.Contains(msg, token) {
			return true
		}
	}
	return false
}

// GetValidAccessToken 并发安全地获取有效 OAuth AccessToken；剩余不足 5 分钟时自动刷新并原子写回凭据盒。
func (tm *TokenManager) GetValidAccessToken(
	ctx context.Context,
	vault *security.Vault,
	accountID, provider, fallbackClientID string,
) (string, error) {
	return tm.getMailAccessToken(ctx, vault, accountID, provider, fallbackClientID, "")
}

// RefreshRejectedGmailToken 不复用被 Gmail 明确拒绝的令牌；并发刷新成功的值可安全复用。
func (tm *TokenManager) RefreshRejectedGmailToken(ctx context.Context, vault *security.Vault, accountID, rejected string) (string, error) {
	return tm.getMailAccessToken(ctx, vault, accountID, "gmail", "", rejected)
}

func (tm *TokenManager) getMailAccessToken(
	ctx context.Context, vault *security.Vault, accountID, provider, fallbackClientID, rejected string,
) (string, error) {
	proxyTag := sysproxy.ContextProxyCacheKey(ctx)
	key := "mail:" + accountID + ":" + proxyTag
	if rejected != "" {
		key = "mail-rejected:" + accountID + ":" + proxyTag
	}
	val, err, _ := tm.sf.Do(key, func() (any, error) {
		unlock := tm.lockToken(accountID)
		defer unlock()
		raw, ok := vault.Get(VaultOAuthKey(accountID))
		if !ok || strings.TrimSpace(raw) == "" {
			return "", apperr.New(apperr.CodeAuthExpired, "本地凭据盒缺少 OAuth 令牌，请重新授权")
		}
		var stored StoredToken
		if err := json.Unmarshal([]byte(raw), &stored); err != nil {
			return "", apperr.New(apperr.CodeAuthExpired, "OAuth 令牌记录已损坏，请重新授权")
		}
		effProvider := strings.TrimSpace(provider)
		if effProvider == "" {
			effProvider = strings.TrimSpace(stored.Provider)
		}
		exp := time.UnixMilli(stored.ExpiryUnixMs)
		if stored.AccessToken != "" && stored.AccessToken != rejected && time.Until(exp) > 5*time.Minute {
			return stored.AccessToken, nil
		}
		if strings.TrimSpace(stored.RefreshToken) == "" {
			return "", apperr.New(apperr.CodeAuthExpired, "授权已过期且无刷新令牌，请重新授权")
		}
		cid := ResolveClientID(effProvider, stored.ClientID)
		if cid == "" {
			cid = ResolveClientID(effProvider, fallbackClientID)
		}
		if cid == "" {
			return "", apperr.New(apperr.CodeAuthExpired, "缺少 OAuth Client ID，请前往设置补充或重新授权")
		}
		oauthCfg, err := buildOAuthConfig(effProvider, cid, "")
		if err != nil {
			return "", err
		}
		tm.mu.RLock()
		if ep, has := tm.endpointOverride[effProvider]; has {
			oauthCfg.Endpoint = ep
		}
		tm.mu.RUnlock()

		httpClient := sysproxy.NewHTTPClientForContext(ctx, 25*time.Second)
		defer httpClient.CloseIdleConnections()
		httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		if effProvider == "outlook" {
			if err := refreshExchangeToken(ctx, httpClient, oauthCfg.Endpoint.TokenURL, cid, &stored); err != nil {
				return "", err
			}
			stored.Provider, stored.ClientID = effProvider, cid
			if err := SaveTokenToVault(vault, accountID, stored); err != nil {
				return "", apperr.Wrap(apperr.CodeInternal, "保存刷新后的 Outlook 令牌失败", err)
			}
			return stored.AccessToken, nil
		}
		tokCtx := context.WithValue(ctx, oauth2.HTTPClient, httpClient)
		src := oauthCfg.TokenSource(tokCtx, &oauth2.Token{
			RefreshToken: stored.RefreshToken,
			Expiry:       time.Now().Add(-time.Minute),
		})
		refreshed, err := src.Token()
		if err != nil {
			if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
				return "", apperr.New(apperr.CodeProxyUnreachable, "无法通过代理连接邮箱授权服务")
			}
			if isOAuthReauthRequiredError(err) {
				return "", apperr.New(apperr.CodeAuthExpired, "邮箱授权已失效或需要重新确认权限，请重新验证")
			}
			return "", apperr.New(apperr.CodeConnFailed, "刷新 OAuth 令牌失败: "+security.RedactSensitive(err.Error()))
		}
		if stored.Provider == "" {
			stored.Provider = effProvider
		}
		if strings.TrimSpace(stored.ClientID) == "" {
			stored.ClientID = cid
		}
		stored.AccessToken = refreshed.AccessToken
		if rt := strings.TrimSpace(refreshed.RefreshToken); rt != "" {
			stored.RefreshToken = rt
		}
		if sc, ok := refreshed.Extra("scope").(string); ok && strings.TrimSpace(sc) != "" {
			stored.Scope = strings.TrimSpace(sc)
		}
		stored.ExpiryUnixMs = refreshed.Expiry.UnixMilli()
		if err := SaveTokenToVault(vault, accountID, stored); err != nil {
			return "", apperr.Wrap(apperr.CodeInternal, "保存刷新后的 OAuth 令牌失败", err)
		}
		return stored.AccessToken, nil
	})
	if err != nil {
		return "", err
	}
	return val.(string), nil
}
