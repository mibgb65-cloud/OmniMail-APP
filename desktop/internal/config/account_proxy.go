package config

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

const (
	AccountProxyInherit = "inherit"
	ProxyProtoHTTPS     = "https"
)

// AccountProxy 描述邮箱账户独立的网络与代理策略；密码仅驻留内存或加密凭据盒，不入 SQLite。
type AccountProxy struct {
	Mode              string `json:"mode"`
	Protocol          string `json:"protocol"`
	Address           string `json:"address"`
	Username          string `json:"username,omitempty"`
	Password          string `json:"password,omitempty"`
	HasPassword       bool   `json:"hasPassword,omitempty"`
	ClearPassword     bool   `json:"clearPassword,omitempty"`
	CopyFromAccountID string `json:"copyFromAccountId,omitempty"`
}

func (p AccountProxy) IsDedicated() bool {
	return p.Mode == ProxyModeCustom
}

func (p AccountProxy) IsDirect() bool {
	return p.Mode == ProxyModeOff
}

func (p AccountProxy) HasOverride() bool {
	return p.Mode == ProxyModeCustom || p.Mode == ProxyModeOff
}

func (p AccountProxy) Sanitized() AccountProxy {
	out := p
	out.HasPassword = (p.HasPassword || p.Password != "") && !p.ClearPassword && p.Mode == ProxyModeCustom
	out.Password = ""
	out.ClearPassword = false
	out.CopyFromAccountID = ""
	return out
}

func (p AccountProxy) CacheKey() string {
	if !p.HasOverride() {
		return AccountProxyInherit
	}
	if p.Mode == ProxyModeOff {
		return ProxyModeOff
	}
	passTag := ""
	if p.Password != "" {
		sum := sha256.Sum256([]byte(p.Password))
		passTag = hex.EncodeToString(sum[:6])
	}
	return strings.Join([]string{p.Mode, p.Protocol, p.Address, p.Username, passTag}, "|")
}

func NormalizeAccountProxy(p AccountProxy) (AccountProxy, error) {
	mode := strings.ToLower(strings.TrimSpace(p.Mode))
	switch mode {
	case "", AccountProxyInherit:
		return AccountProxy{Mode: AccountProxyInherit}, nil
	case ProxyModeOff:
		return AccountProxy{Mode: ProxyModeOff}, nil
	case ProxyModeCustom:
		return normalizeCustomAccountProxy(p)
	default:
		return AccountProxy{}, apperr.New(apperr.CodeInvalidInput, "邮箱账户的代理模式无效")
	}
}

func normalizeCustomAccountProxy(p AccountProxy) (AccountProxy, error) {
	invalid := func(msg string) (AccountProxy, error) {
		return AccountProxy{}, apperr.New(apperr.CodeInvalidInput, msg)
	}
	rawAddr := strings.TrimSpace(p.Address)
	proto := normalizeAccountProxyProto(p.Protocol)
	if rawAddr == "" || len(rawAddr) > 512 || !utf8.ValidString(rawAddr) ||
		strings.ContainsAny(rawAddr, `\?#`) ||
		strings.ContainsFunc(rawAddr, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return invalid("请输入有效的代理主机与端口，不要包含路径或查询参数")
	}
	if scheme, rest, ok := strings.Cut(rawAddr, "://"); ok {
		proto = normalizeAccountProxyProto(scheme)
		rawAddr = rest
	}
	if proto == "" {
		return invalid("代理协议不受支持，请选择 HTTP、HTTPS 或 SOCKS5")
	}
	u, err := url.Parse(proto + "://" + rawAddr)
	if err != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return invalid("请输入有效的代理主机与端口，不要包含路径或查询参数")
	}
	host, portText, err := net.SplitHostPort(u.Host)
	port, portErr := strconv.ParseUint(portText, 10, 16)
	if err != nil || portErr != nil || port == 0 || !validProxyHost(host) {
		return invalid("请输入有效的代理主机与端口（例如 127.0.0.1:7890）")
	}

	user := strings.TrimSpace(p.Username)
	pass := p.Password
	if u.User != nil {
		if user == "" {
			user = u.User.Username()
		}
		if pwd, hasPwd := u.User.Password(); hasPwd && pass == "" {
			pass = pwd
		}
	}
	if len(user) > 256 || !utf8.ValidString(user) || strings.ContainsFunc(user, unicode.IsControl) {
		return invalid("代理用户名格式无效")
	}
	if len(pass) > 512 || !utf8.ValidString(pass) || strings.ContainsAny(pass, "\x00\r\n") {
		return invalid("代理密码格式无效")
	}
	if pass != "" && user == "" {
		return invalid("填写代理密码时需同时提供代理用户名")
	}
	copyID := strings.TrimSpace(p.CopyFromAccountID)
	if len(copyID) > 128 || strings.ContainsFunc(copyID, unicode.IsControl) {
		return invalid("复制来源邮箱标识无效")
	}
	hasPass := (p.HasPassword || pass != "") && !p.ClearPassword && user != ""
	if p.ClearPassword || user == "" {
		pass = ""
	}
	return AccountProxy{
		Mode:              ProxyModeCustom,
		Protocol:          proto,
		Address:           net.JoinHostPort(strings.ToLower(host), strconv.FormatUint(port, 10)),
		Username:          user,
		Password:          pass,
		HasPassword:       hasPass,
		ClearPassword:     p.ClearPassword,
		CopyFromAccountID: copyID,
	}, nil
}

func normalizeAccountProxyProto(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", ProxyProtoHTTP:
		return ProxyProtoHTTP
	case ProxyProtoHTTPS:
		return ProxyProtoHTTPS
	case ProxyProtoSOCKS5, "socks5h", "socks":
		return ProxyProtoSOCKS5
	default:
		return ""
	}
}
