package sysproxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/security"
)

type ProxyPolicy struct {
	Mode     string
	Protocol string
	Address  string
}

var activePolicy = struct {
	sync.RWMutex
	value ProxyPolicy
}{value: ProxyPolicy{Mode: config.ProxyModeSystem, Protocol: config.ProxyProtoHTTP}}

func SetActiveProxyPolicy(p ProxyPolicy) {
	activePolicy.Lock()
	activePolicy.value = p
	activePolicy.Unlock()
}

func GetActiveProxyPolicy() ProxyPolicy {
	activePolicy.RLock()
	defer activePolicy.RUnlock()
	return activePolicy.value
}

func resolvePolicy(target *url.URL, p ProxyPolicy) (*url.URL, error) {
	if p.Mode == config.ProxyModeOff || target == nil || target.Host == "" {
		return nil, nil
	}
	host := strings.TrimSuffix(target.Hostname(), ".")
	if strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback() {
		return nil, nil
	}
	if p.Mode != config.ProxyModeCustom {
		return resolveWithSources(target, os.Getenv, readSystemProxyConfig)
	}
	protocol, address, err := config.NormalizeProxyEndpoint(p.Protocol, p.Address)
	if err != nil {
		return nil, proxyUnavailable(err)
	}
	return &url.URL{Scheme: protocol, Host: address}, nil
}

func proxyUnavailable(err error) error {
	return apperr.Wrap(apperr.CodeProxyUnreachable, "代理无法建立连接，请检查地址、端口和代理节点", err)
}

func proxyStatusErr(code int) error {
	if code == http.StatusProxyAuthRequired {
		return apperr.New(apperr.CodeProxyUnreachable, "代理认证失败 (HTTP 407)，请检查代理用户名与密码")
	}
	return proxyConnectStatus(code)
}

func wrapSOCKS5Err(err error) error {
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "authentication") {
		return apperr.Wrap(apperr.CodeProxyUnreachable, "代理认证失败 (SOCKS5)，请检查代理用户名与密码", err)
	}
	return err
}

type proxyConnectStatus int

func (s proxyConnectStatus) Error() string {
	return fmt.Sprintf("代理拒绝目标端口: HTTP %d", int(s))
}

// 代理自身不可达与代理拒绝特定目标不同；后者可以通过同一代理尝试其他端口。
func IsProxyTargetBlocked(err error) bool {
	var status proxyConnectStatus
	if errors.As(err, &status) {
		return status == http.StatusForbidden || status == http.StatusBadGateway || status == http.StatusGatewayTimeout
	}
	for cause := err; cause != nil; cause = errors.Unwrap(cause) {
		for _, reason := range []string{"connection not allowed by ruleset", "network unreachable", "host unreachable", "connection refused"} {
			if strings.HasSuffix(cause.Error(), "unknown error "+reason) {
				return true
			}
		}
	}
	return false
}

func InspectSystemProxy() (string, bool) {
	// 状态显示检测结果，不把认证信息或指定目标的绕过规则暴露给界面。
	target := &url.URL{Scheme: "https", Host: proxyTestHost}
	u, err := resolveWithSources(target, func(key string) string {
		if strings.EqualFold(key, "NO_PROXY") {
			return ""
		}
		return os.Getenv(key)
	}, func() (systemProxyConfig, bool) {
		sc, ok := readSystemProxyConfig()
		sc.Override = ""
		return sc, ok
	})
	if err != nil || u == nil || u.Host == "" {
		return "", false
	}
	return security.RedactSensitive(ensurePort(u.Host, u.Scheme)), true
}

func dialWithPolicy(ctx context.Context, dialer *net.Dialer, addr string, p ProxyPolicy) (net.Conn, TCPRoute, error) {
	u, err := resolvePolicy(&url.URL{Scheme: "https", Host: addr}, p)
	strict := p.Mode == config.ProxyModeCustom
	if err != nil && strict {
		return nil, TCPRouteProxy, err
	}
	conn, route, err := dialTunnel(ctx, dialer, addr, u, strict)
	if route == TCPRouteProxy && u != nil {
		route = TCPRoute("经代理 " + security.RedactSensitive(ensurePort(u.Host, u.Scheme)))
	}
	return conn, route, err
}

const proxyTestHost = "connectivitycheck.gstatic.com"

type ProxyTestResult struct {
	OK        bool   `json:"ok"`
	LatencyMs int64  `json:"latencyMs"`
	Route     string `json:"route"`
	ErrorCode string `json:"errorCode,omitempty"`
	Message   string `json:"message"`
}

func TestProxyConnectivity(ctx context.Context, p ProxyPolicy) ProxyTestResult {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	start := time.Now()
	target := net.JoinHostPort(proxyTestHost, "443")
	// 测试代理时不要悄悄直连，否则无法区分代理正常与代理不可达。
	u, err := resolvePolicy(&url.URL{Scheme: "https", Host: target}, p)
	result := ProxyTestResult{}
	if err == nil {
		var conn net.Conn
		var route TCPRoute
		conn, route, err = dialTunnel(ctx, nil, target, u, true)
		result.Route = string(route)
		if conn != nil {
			_ = conn.Close()
		}
	}
	result.LatencyMs = time.Since(start).Milliseconds()
	result.OK = err == nil
	if result.OK {
		result.Message = "连接成功"
	} else if apperr.CodeOf(err) == apperr.CodeProxyUnreachable || u != nil {
		result.ErrorCode, result.Message = apperr.CodeProxyUnreachable, "代理连接失败，请检查代理端口与节点是否可用"
	} else {
		result.ErrorCode, result.Message = apperr.CodeConnFailed, "无法连接测试目标，请检查网络"
	}
	return result
}
