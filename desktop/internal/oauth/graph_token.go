package oauth

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

const OutlookGraphSendScope = "https://graph.microsoft.com/Mail.Send"

func (tm *TokenManager) lockToken(accountID string) func() {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(accountID))
	lock := &tm.refreshLocks[hash.Sum32()%uint32(len(tm.refreshLocks))]
	lock.Lock()
	return lock.Unlock
}

func (tm *TokenManager) StoreToken(vault *security.Vault, accountID string, tok StoredToken) error {
	unlock := tm.lockToken(accountID)
	defer unlock()
	return SaveTokenToVault(vault, accountID, tok)
}

// PrepareOutlookGraph 只兑换发件权限；不探测收件箱、不向用户发送测试邮件。
func (tm *TokenManager) PrepareOutlookGraph(ctx context.Context, tok *StoredToken) error {
	if tok.Provider != "outlook" || tok.ClientID == "" || tok.RefreshToken == "" {
		return graphReauthError()
	}
	tm.mu.RLock()
	ep := tm.endpointOverride["outlook"].TokenURL
	tm.mu.RUnlock()
	if ep == "" {
		ep = outlookTokenURL
	}
	client := sysproxy.NewHTTPClientForContext(ctx, 20*time.Second)
	defer client.CloseIdleConnections()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return refreshGraphToken(ctx, client, ep, tok)
}

func graphReauthError() error {
	return apperr.New(apperr.CodeAuthExpired, "未取得 Outlook 发件权限，请重新授权并允许应用代你发送邮件")
}

type outlookRefreshReply struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
}

func refreshOutlookResource(ctx context.Context, client *http.Client, endpoint, cid, refresh, scope string) (outlookRefreshReply, error) {
	var reply outlookRefreshReply
	form := url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {refresh},
		"client_id": {cid}, "scope": {scope},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return reply, apperr.New(apperr.CodeInternal, "无法创建 Outlook 令牌请求")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
			return reply, apperr.New(apperr.CodeProxyUnreachable, "无法通过代理连接 Microsoft 授权服务")
		}
		return reply, apperr.New(apperr.CodeConnFailed, "无法连接 Microsoft 授权服务")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return reply, apperr.New(apperr.CodeAuthExpired, "Outlook 授权已失效或需要重新确认权限，请重新验证")
	}
	if resp.StatusCode != http.StatusOK {
		return reply, apperr.New(apperr.CodeConnFailed, "Microsoft 授权服务暂不可用")
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 128<<10)).Decode(&reply)
	if err != nil || !validGraphToken(reply.AccessToken) ||
		!strings.EqualFold(reply.TokenType, "Bearer") || reply.ExpiresIn <= 0 || reply.ExpiresIn > 86400 {
		return outlookRefreshReply{}, apperr.New(apperr.CodeAuthExpired, "Microsoft 未返回有效授权")
	}
	return reply, nil
}

func refreshGraphToken(ctx context.Context, client *http.Client, endpoint string, tok *StoredToken) error {
	reply, err := refreshOutlookResource(ctx, client, endpoint, tok.ClientID, tok.RefreshToken, OutlookGraphSendScope+" offline_access")
	if err != nil {
		if apperr.CodeOf(err) == apperr.CodeAuthExpired {
			return graphReauthError()
		}
		return err
	}
	allowed := false
	for _, scope := range strings.Fields(reply.Scope) {
		allowed = allowed || strings.EqualFold(scope, "Mail.Send") || strings.EqualFold(scope, OutlookGraphSendScope)
	}
	if !allowed {
		return graphReauthError()
	}
	tok.GraphAccessToken = reply.AccessToken
	tok.GraphExpiryUnixMs = time.Now().Add(time.Duration(reply.ExpiresIn) * time.Second).UnixMilli()
	if validGraphToken(reply.RefreshToken) {
		tok.RefreshToken = reply.RefreshToken
	}
	return nil
}

func validGraphToken(token string) bool {
	return token != "" && len(token) <= 64<<10 && strings.IndexFunc(token, func(r rune) bool { return r < 33 || r > 126 }) < 0
}

func refreshExchangeToken(ctx context.Context, client *http.Client, endpoint, clientID string, tok *StoredToken) error {
	reply, err := refreshOutlookResource(ctx, client, endpoint, clientID, tok.RefreshToken, strings.Join(outlookMailScopes(), " "))
	if err != nil {
		return err
	}
	tok.AccessToken = reply.AccessToken
	tok.ExpiryUnixMs = time.Now().Add(time.Duration(reply.ExpiresIn) * time.Second).UnixMilli()
	if reply.Scope != "" {
		tok.Scope = reply.Scope
	}
	if validGraphToken(reply.RefreshToken) {
		tok.RefreshToken = reply.RefreshToken
	}
	return nil
}

func (tm *TokenManager) GetOutlookGraphToken(ctx context.Context, vault *security.Vault, accountID, rejectedToken string) (string, error) {
	unlock := tm.lockToken(accountID)
	defer unlock()
	raw, ok := vault.Get(VaultOAuthKey(accountID))
	var stored StoredToken
	if !ok || json.Unmarshal([]byte(raw), &stored) != nil || stored.Provider != "outlook" {
		return "", graphReauthError()
	}
	if validGraphToken(stored.GraphAccessToken) && stored.GraphAccessToken != rejectedToken &&
		time.Until(time.UnixMilli(stored.GraphExpiryUnixMs)) > 2*time.Minute {
		return stored.GraphAccessToken, nil
	}
	if err := tm.PrepareOutlookGraph(ctx, &stored); err != nil {
		return "", err
	}
	if err := SaveTokenToVault(vault, accountID, stored); err != nil {
		return "", apperr.New(apperr.CodeInternal, "保存 Outlook 发件令牌失败")
	}
	return stored.GraphAccessToken, nil
}
