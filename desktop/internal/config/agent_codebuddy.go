package config

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

const (
	CodebuddyAuthInternal   = "internal"
	CodebuddyAuthSelfHosted = "selfhosted"
	CodebuddyAuthIOA        = "ioa"
	CodebuddyAuthExternal   = "external"
)

func IsValidCodebuddyAuthMode(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case CodebuddyAuthInternal, CodebuddyAuthSelfHosted, CodebuddyAuthIOA, CodebuddyAuthExternal:
		return true
	default:
		return false
	}
}

func NormalizeCodebuddyAuthMode(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	if IsValidCodebuddyAuthMode(v) {
		return v
	}
	return CodebuddyAuthInternal
}

// NormalizeCodebuddyEndpoint 校验并规范化企业专属域名 / 私有化网关地址：
// 允许空字符串（表示未设置）；非空时若未写协议头自动补全 https://，
// 仅放行不含内嵌账密、查询参数、锚点或控制字符的合法 https:// 主机或子路径。
func NormalizeCodebuddyEndpoint(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) > 512 || !utf8.ValidString(trimmed) || strings.IndexFunc(trimmed, unicode.IsControl) >= 0 {
		return "", invalidCodebuddyEndpoint()
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "http://") {
		return "", apperr.New(apperr.CodeInvalidInput, "WorkBuddy 企业专属域名必须使用安全的 https:// 地址")
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	if strings.ContainsAny(trimmed, "?#\\ ") {
		return "", invalidCodebuddyEndpoint()
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" {
		return "", invalidCodebuddyEndpoint()
	}
	host := strings.ToLower(u.Hostname())
	if !strings.Contains(host, ".") && host != "localhost" {
		return "", invalidCodebuddyEndpoint()
	}
	if port := u.Port(); port != "" {
		if n, pErr := strconv.Atoi(port); pErr != nil || n < 1 || n > 65535 {
			return "", invalidCodebuddyEndpoint()
		}
		u.Host = host + ":" + port
	} else {
		u.Host = host
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func invalidCodebuddyEndpoint() error {
	return apperr.New(apperr.CodeInvalidInput, "请输入有效的企业专属域名（如 https://corp.sso.copilot.tencent.com）")
}
