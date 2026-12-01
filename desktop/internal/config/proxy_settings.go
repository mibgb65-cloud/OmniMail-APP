package config

import (
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

const (
	ProxyModeSystem  = "system"
	ProxyModeCustom  = "custom"
	ProxyModeOff     = "off"
	ProxyProtoHTTP   = "http"
	ProxyProtoSOCKS5 = "socks5"
)

func NormalizeProxyEndpoint(protocol, rawAddr string) (string, string, error) {
	invalid := func() (string, string, error) {
		return "", "", apperr.New(apperr.CodeInvalidInput, "请输入有效的代理主机与端口，不要填写账号密码或路径")
	}
	if len(rawAddr) > 512 || !utf8.ValidString(rawAddr) ||
		strings.ContainsAny(rawAddr, `\@?#%`) ||
		strings.ContainsFunc(rawAddr, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return invalid()
	}
	if scheme, address, ok := strings.Cut(rawAddr, "://"); ok {
		protocol, rawAddr = strings.ToLower(scheme), address
	}
	if protocol != ProxyProtoHTTP && protocol != ProxyProtoSOCKS5 {
		return invalid()
	}
	u, err := url.Parse(protocol + "://" + rawAddr)
	if err != nil || u.Path != "" || u.User != nil {
		return invalid()
	}
	host, portText, err := net.SplitHostPort(u.Host)
	port, portErr := strconv.ParseUint(portText, 10, 16)
	if err != nil || portErr != nil || port == 0 || !validProxyHost(host) {
		return invalid()
	}
	return protocol, net.JoinHostPort(strings.ToLower(host), strconv.FormatUint(port, 10)), nil
}

func validProxyHost(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	if len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range strings.ToLower(label) {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

// ResolveProxySettingsPatch 校验合并后的字段，不能只检查本次提交的地址。
func ResolveProxySettingsPatch(s AppSettings, p AppSettingsPatch) (AppSettings, error) {
	if p.ProxyMode == nil && p.ProxyProtocol == nil && p.ProxyAddress == nil {
		return s, nil
	}
	if p.ProxyMode != nil {
		s.ProxyMode = *p.ProxyMode
	}
	if p.ProxyProtocol != nil {
		s.ProxyProtocol = *p.ProxyProtocol
	}
	if p.ProxyAddress != nil {
		s.ProxyAddress = *p.ProxyAddress
	}
	if s.ProxyMode != ProxyModeSystem && s.ProxyMode != ProxyModeCustom && s.ProxyMode != ProxyModeOff {
		return s, apperr.New(apperr.CodeInvalidInput, "代理模式无效")
	}
	if s.ProxyProtocol != ProxyProtoHTTP && s.ProxyProtocol != ProxyProtoSOCKS5 {
		return s, apperr.New(apperr.CodeInvalidInput, "代理协议无效")
	}
	if s.ProxyAddress != "" || s.ProxyMode == ProxyModeCustom {
		protocol, address, err := NormalizeProxyEndpoint(s.ProxyProtocol, s.ProxyAddress)
		if err != nil {
			return s, err
		}
		s.ProxyProtocol, s.ProxyAddress = protocol, address
	}
	return s, nil
}

func normalizeStoredProxySettings(s *AppSettings) {
	p := AppSettingsPatch{ProxyMode: &s.ProxyMode, ProxyProtocol: &s.ProxyProtocol, ProxyAddress: &s.ProxyAddress}
	if normalized, err := ResolveProxySettingsPatch(*s, p); err == nil {
		*s = normalized
	} else if s.ProxyMode == ProxyModeCustom || s.ProxyMode == ProxyModeOff {
		// 旧地址有误时保留原路由限制，不能自动打开系统代理或外部直连。
		s.ProxyProtocol, s.ProxyAddress = ProxyProtoHTTP, ""
	} else {
		s.ProxyMode, s.ProxyProtocol, s.ProxyAddress = ProxyModeSystem, ProxyProtoHTTP, ""
	}
}
