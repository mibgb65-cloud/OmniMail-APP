package oauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"omnimail/internal/apperr"
)

var (
	googleClientID     string
	googleClientSecret string
	outlookClientID    string
)

type StoredToken struct {
	Provider     string `json:"provider"`
	ClientID     string `json:"clientId"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Scope        string `json:"scope,omitempty"`
	ExpiryUnixMs int64  `json:"expiryUnixMs"`
}

type FlowStartResult struct {
	FlowID    string `json:"flowId"`
	AuthURL   string `json:"authUrl"`
	ExpiresAt int64  `json:"expiresAt"`
}

type CompletedOAuth struct {
	FlowID      string
	Provider    string
	Email       string
	DisplayName string
	Token       StoredToken
}

type pendingFlow struct {
	id       string
	provider string
	server   *http.Server
	listener net.Listener
	cancel   context.CancelFunc
}

type Manager struct {
	mu               sync.Mutex
	flows            map[string]*pendingFlow
	endpointOverride map[string]oauth2.Endpoint
}

func NewManager() *Manager {
	return &Manager{flows: make(map[string]*pendingFlow)}
}

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func ResolveClientID(provider, customID string) string {
	if c := strings.TrimSpace(customID); c != "" {
		return c
	}
	if provider == "gmail" {
		if env := firstNonEmptyEnv("GOOGLE_OAUTH_CLIENT_ID", "OMNIMAIL_GOOGLE_CLIENT_ID"); env != "" {
			return env
		}
		return strings.TrimSpace(googleClientID)
	}
	if provider == "outlook" {
		if env := firstNonEmptyEnv("OUTLOOK_OAUTH_CLIENT_ID", "OMNIMAIL_OUTLOOK_CLIENT_ID"); env != "" {
			return env
		}
		return strings.TrimSpace(outlookClientID)
	}
	return ""
}

func resolveGoogleClientSecret(activeClientID string) string {
	active := strings.TrimSpace(activeClientID)
	if active == "" {
		return ""
	}
	envCID := firstNonEmptyEnv("GOOGLE_OAUTH_CLIENT_ID", "OMNIMAIL_GOOGLE_CLIENT_ID")
	envSec := firstNonEmptyEnv("GOOGLE_OAUTH_CLIENT_SECRET", "OMNIMAIL_GOOGLE_CLIENT_SECRET")
	if envSec != "" && (envCID == "" || strings.EqualFold(active, envCID)) {
		return envSec
	}
	builtCID := strings.TrimSpace(googleClientID)
	builtSec := strings.TrimSpace(googleClientSecret)
	if builtSec != "" && builtCID != "" && strings.EqualFold(active, builtCID) {
		return builtSec
	}
	return ""
}

func buildOAuthConfig(provider, clientID, redirectURL string) (*oauth2.Config, error) {
	switch provider {
	case "gmail":
		return &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: resolveGoogleClientSecret(clientID),
			Endpoint:     google.Endpoint,
			RedirectURL:  redirectURL,
			Scopes:       []string{"https://mail.google.com/", "openid", "email", "profile"},
		}, nil
	case "outlook":
		// Microsoft Entra 公开桌面客户端（Public Client）严格采用 PKCE S256，不携带任何 Client Secret。
		return &oauth2.Config{
			ClientID: clientID,
			Endpoint: oauth2.Endpoint{
				AuthURL:   outlookAuthURL,
				TokenURL:  outlookTokenURL,
				AuthStyle: oauth2.AuthStyleInParams,
			},
			RedirectURL: redirectURL,
			Scopes: []string{
				"offline_access",
				OutlookScopeIMAP,
				OutlookScopeSMTP,
				"openid", "email", "profile",
			},
		}, nil
	default:
		return nil, apperr.New(apperr.CodeInvalidInput, "该邮箱服务商不支持 OAuth2 流程")
	}
}

func missingClientIDAdvice(provider string) string {
	if provider == "outlook" {
		return "当前构建未预置 Outlook OAuth Client ID，请前往「设置 → 邮箱账户」填写自建 Microsoft Entra 公开客户端（Public Client）Client ID 后重试"
	}
	return "当前开源构建未预置 Google OAuth Client ID，可前往「设置 → 邮箱账户」填入自建 Client ID，或改用「16 位应用专用密码」直接连接"
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func parseIDTokenClaims(rawIDToken string) (email, name string) {
	parts := strings.Split(rawIDToken, ".")
	if len(parts) < 2 {
		return "", ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ""
	}
	var claims map[string]any
	if json.Unmarshal(payload, &claims) != nil {
		return "", ""
	}
	for _, k := range []string{"email", "preferred_username", "upn"} {
		if v, ok := claims[k].(string); ok && strings.Contains(strings.TrimSpace(v), "@") {
			email = strings.TrimSpace(v)
			break
		}
	}
	if v, ok := claims["name"].(string); ok {
		name = strings.TrimSpace(v)
	}
	return email, name
}

func callbackHTML(ok bool, detail string) string {
	title, color := "授权已完成，请返回 OmniMail", "#059669"
	if !ok {
		title, color = "授权未完成", "#DC2626"
	}
	return fmt.Sprintf(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>OmniMail OAuth</title></head>
<body style="font-family:system-ui,sans-serif;display:flex;align-items:center;justify-content:center;height:90vh;background:#f8fafc;color:#0f172a;">
<div style="background:#fff;padding:32px 40px;border-radius:16px;box-shadow:0 8px 24px rgba(15,23,42,.08);text-align:center;max-width:420px;">
<h2 style="margin:0 0 10px;color:%s;">%s</h2><p style="margin:0;color:#64748b;font-size:14px;">%s</p></div></body></html>`, color, title, detail)
}
