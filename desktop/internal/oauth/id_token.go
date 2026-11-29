package oauth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// MicrosoftConsumerTenantID 是 Microsoft Entra 个人微软账户（MSA）的全局固定租户 GUID。
const MicrosoftConsumerTenantID = "9188040d-6c67-4c5b-b112-36a304b66dad"

func (c CompletedOAuth) IsMicrosoftConsumer() bool {
	return strings.EqualFold(strings.TrimSpace(c.TenantID), MicrosoftConsumerTenantID)
}

func isMicrosoftConsumerMailAddr(addr string) bool {
	low := strings.ToLower(strings.TrimSpace(addr))
	at := strings.LastIndexByte(low, '@')
	if at < 0 || at == len(low)-1 {
		return false
	}
	d := low[at+1:]
	if d == "msn.com" || d == "windowslive.com" || d == "livemail.tw" {
		return true
	}
	for _, p := range []string{"outlook.", "hotmail.", "live."} {
		if strings.HasPrefix(d, p) && len(d) > len(p) {
			return true
		}
	}
	return false
}

func parseIDTokenClaims(rawIDToken string) (email, name string) {
	e, n, _ := parseIDTokenClaimsForProvider("", rawIDToken)
	return e, n
}

func parseIDTokenClaimsForProvider(provider, rawIDToken string) (email, name, tenantID string) {
	parts := strings.Split(rawIDToken, ".")
	if len(parts) < 2 {
		return "", "", ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", "", ""
	}
	var claims map[string]any
	if json.Unmarshal(payload, &claims) != nil {
		return "", "", ""
	}
	if tid, ok := claims["tid"].(string); ok {
		tenantID = strings.TrimSpace(tid)
	}
	if v, ok := claims["name"].(string); ok {
		name = strings.TrimSpace(v)
	}

	if provider == "outlook" {
		order := []string{"preferred_username", "upn", "email"}
		if strings.EqualFold(tenantID, MicrosoftConsumerTenantID) {
			order = []string{"preferred_username", "email", "upn"}
			for _, k := range order {
				if v, ok := claims[k].(string); ok && isMicrosoftConsumerMailAddr(v) {
					return strings.TrimSpace(v), name, tenantID
				}
			}
		}
		for _, k := range order {
			if v, ok := claims[k].(string); ok && strings.Contains(strings.TrimSpace(v), "@") {
				return strings.TrimSpace(v), name, tenantID
			}
		}
		return "", name, tenantID
	}

	for _, k := range []string{"email", "preferred_username", "upn"} {
		if v, ok := claims[k].(string); ok && strings.Contains(strings.TrimSpace(v), "@") {
			email = strings.TrimSpace(v)
			break
		}
	}
	return email, name, tenantID
}
