package sysproxy

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

type accountProxyKey struct{}

func WithAccountProxy(ctx context.Context, p config.AccountProxy) context.Context {
	if p.Mode == "" {
		return ctx
	}
	return context.WithValue(ctx, accountProxyKey{}, p)
}

func accountProxyFromContext(ctx context.Context) config.AccountProxy {
	p, _ := ctx.Value(accountProxyKey{}).(config.AccountProxy)
	return p
}

func ContextAccountProxy(ctx context.Context) config.AccountProxy {
	return accountProxyFromContext(ctx)
}

func ContextProxyCacheKey(ctx context.Context) string {
	return accountProxyFromContext(ctx).CacheKey()
}

func resolveAccountProxy(p config.AccountProxy) (*url.URL, error) {
	valid, err := config.NormalizeAccountProxy(p)
	if err != nil {
		return nil, proxyUnavailable(err)
	}
	if valid.Mode == config.ProxyModeOff || valid.Mode == config.AccountProxyInherit {
		return nil, nil
	}
	// 专用模式不读取系统绕过列表或 NO_PROXY；OAuth 本机回调属于入站监听，不走拨号层。
	u := &url.URL{Scheme: valid.Protocol, Host: valid.Address}
	if valid.Username != "" {
		u.User = url.UserPassword(valid.Username, valid.Password)
	}
	return u, nil
}

// PreflightAccountProxy 在唤起外部浏览器前预检专用代理连通与鉴权，防止忘开代理时裸连打开授权页。
func PreflightAccountProxy(ctx context.Context, p config.AccountProxy, targetAddr string) error {
	if !p.IsDedicated() {
		return nil
	}
	u, err := resolveAccountProxy(p)
	if err != nil {
		return err
	}
	preCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if strings.TrimSpace(targetAddr) != "" {
		conn, _, dialErr := dialTunnel(preCtx, nil, targetAddr, u, true)
		if dialErr != nil {
			return dialErr
		}
		_ = conn.Close()
		return nil
	}
	proxyAddr := ensurePort(u.Host, u.Scheme)
	conn, dialErr := (&net.Dialer{Timeout: 4 * time.Second}).DialContext(preCtx, "tcp", proxyAddr)
	if dialErr != nil {
		return proxyUnavailable(dialErr)
	}
	_ = conn.Close()
	return nil
}

func TestAccountProxyConnectivity(ctx context.Context, p config.AccountProxy) ProxyTestResult {
	norm, err := config.NormalizeAccountProxy(p)
	if err != nil {
		return ProxyTestResult{ErrorCode: apperr.CodeInvalidInput, Message: err.Error()}
	}
	if norm.Mode == config.AccountProxyInherit {
		return TestProxyConnectivity(ctx, GetActiveProxyPolicy())
	}
	if norm.Mode == config.ProxyModeOff {
		return TestProxyConnectivity(ctx, ProxyPolicy{Mode: config.ProxyModeOff})
	}
	tCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	start := time.Now()
	target := net.JoinHostPort(proxyTestHost, "443")
	u, err := resolveAccountProxy(norm)
	res := ProxyTestResult{}
	if err == nil {
		var conn net.Conn
		var route TCPRoute
		conn, route, err = dialTunnel(tCtx, nil, target, u, true)
		res.Route = string(route)
		if conn != nil {
			_ = conn.Close()
		}
	}
	res.LatencyMs = time.Since(start).Milliseconds()
	res.OK = err == nil
	if res.OK {
		res.Message = "连接成功"
	} else {
		res.ErrorCode = apperr.CodeProxyUnreachable
		res.Message = apperr.MessageOf(err, "专用代理连接失败，请检查地址、端口、账号密码或身份验证及节点状态")
	}
	return res
}

func NewHTTPTransportForContext(ctx context.Context, base *http.Transport) http.RoundTripper {
	return &policyTransport{base: base, account: accountProxyFromContext(ctx), route: RouteFromContext(ctx)}
}

func NewHTTPClientForContext(ctx context.Context, timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: NewHTTPTransportForContext(ctx, http.DefaultTransport.(*http.Transport)),
		Timeout:   timeout,
	}
}
