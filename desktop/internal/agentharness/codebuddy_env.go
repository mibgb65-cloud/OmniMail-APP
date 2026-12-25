package agentharness

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"omnimail/internal/config"
)

func resolveCodeBuddyAuthConfig(profileDir string) (authMode string, endpoint string) {
	if strings.TrimSpace(profileDir) == "" {
		return config.CodebuddyAuthInternal, ""
	}
	s := config.LoadProfileSettings(profileDir)
	return config.NormalizeCodebuddyAuthMode(s.AgentCodebuddyAuthMode), strings.TrimSpace(s.AgentCodebuddyEndpoint)
}

func codeBuddyEnvAndMethod(authMode string) (envName string, methodID string) {
	switch config.NormalizeCodebuddyAuthMode(authMode) {
	case config.CodebuddyAuthSelfHosted:
		return "selfhosted", "selfhosted"
	case config.CodebuddyAuthIOA:
		return "iOA", "iOA"
	case config.CodebuddyAuthExternal:
		return "external", "external"
	default:
		return "internal", "internal"
	}
}

func codeBuddyModeLabel(authMode string) string {
	switch config.NormalizeCodebuddyAuthMode(authMode) {
	case config.CodebuddyAuthSelfHosted:
		return "企业专属域名版"
	case config.CodebuddyAuthIOA:
		return "腾讯办公网 iOA"
	case config.CodebuddyAuthExternal:
		return "国际版"
	default:
		return "国内版（微信/企业微信与腾讯云）"
	}
}

func writeCodeBuddySettingsOverlay(profileDir, authMode, endpoint string) (string, func(), error) {
	noop := func() {}
	if config.NormalizeCodebuddyAuthMode(authMode) != config.CodebuddyAuthSelfHosted || strings.TrimSpace(endpoint) == "" {
		return "", noop, nil
	}
	privDir := filepath.Join(profileDir, "agent-mcp-tmp")
	if err := os.MkdirAll(privDir, 0o700); err != nil {
		return "", noop, err
	}
	_ = os.Chmod(privDir, 0o700)
	rnd := make([]byte, 6)
	_, _ = rand.Read(rnd)
	cfgPath := filepath.Join(privDir, "cbc-settings-"+hex.EncodeToString(rnd)+".json")
	raw, err := json.Marshal(map[string]string{"enterpriseEndpoint": strings.TrimSpace(endpoint)})
	if err != nil {
		return "", noop, err
	}
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		return "", noop, err
	}
	_ = os.Chmod(cfgPath, 0o600)
	return cfgPath, func() { _ = os.Remove(cfgPath) }, nil
}

func isTrustedCodeBuddyAuthURL(raw, authMode string) bool {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 0 || len(trimmed) > 8192 || strings.IndexFunc(trimmed, unicode.IsControl) >= 0 || strings.ContainsAny(trimmed, " \t\r\n") {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return false
	}
	if config.NormalizeCodebuddyAuthMode(authMode) == config.CodebuddyAuthSelfHosted {
		// 企业专属域名/私有化部署常对接企业自建 OIDC/SAML/CAS、企业微信、飞书或钉钉 SSO，放行非回环的合法 HTTPS 授权地址
		return strings.Contains(host, ".")
	}
	for _, allowed := range []string{
		"copilot.tencent.com", "codebuddy.cn", "workbuddy.cn", "codebuddy.ai",
		"copilot.qq.com", "tencentbuddy.com", "qq.com", "tencent.com", "github.com", "google.com",
	} {
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return true
		}
	}
	return false
}
