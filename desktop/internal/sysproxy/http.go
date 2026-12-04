package sysproxy

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"omnimail/internal/config"
)

type policyTransport struct {
	mu       sync.Mutex
	base     *http.Transport
	account  config.AccountProxy
	route    *Route
	active   *http.Transport
	selected ProxyPolicy
}

func (t *policyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.route.check(); err != nil {
		return nil, err
	}
	return t.transport().RoundTrip(req)
}

func (t *policyTransport) transport() *http.Transport {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.account.HasOverride() {
		if t.active == nil {
			t.active = t.base.Clone()
			t.active.Proxy = nil
			t.active.DialTLSContext = nil
			t.active.DialTLS = nil
			// Go 的 HTTP 拨号不一定继承请求取消；固定策略随连接池保存，
			// 不从临时拨号上下文或全局代理推断路线。
			t.active.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
				conn, _, err := DialTCPContext(WithAccountProxy(WithRoute(ctx, t.route), t.account), nil, addr)
				return conn, err
			}
		}
		return t.active
	}
	p := GetActiveProxyPolicy()
	if t.active != nil && t.selected == p {
		return t.active
	}
	if t.active != nil {
		t.active.CloseIdleConnections()
	}
	tr := t.base.Clone()
	tr.Proxy = nil
	switch p.Mode {
	case config.ProxyModeOff:
	case config.ProxyModeCustom:
		// 自定义 HTTP 对明文 HTTP 请求也走 CONNECT，避免复用旧模式的直连池。
		tr.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
			conn, _, err := dialWithPolicy(ctx, nil, addr, p)
			return conn, err
		}
	default:
		tr.Proxy = func(req *http.Request) (*url.URL, error) { return resolvePolicy(req.URL, p) }
	}
	if t.route != nil {
		dial := tr.DialContext
		if dial == nil {
			dial = (&net.Dialer{Timeout: 30 * time.Second}).DialContext
		}
		tr.DialTLSContext, tr.DialTLS = nil, nil
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if err := t.route.check(); err != nil {
				return nil, err
			}
			ctx, stop := t.route.dialContext(ctx)
			defer stop()
			return t.route.track(dial(ctx, network, addr))
		}
	}
	t.active, t.selected = tr, p
	return tr
}

func (t *policyTransport) CloseIdleConnections() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active != nil {
		t.active.CloseIdleConnections()
	}
}

func NewHTTPTransport(base *http.Transport) http.RoundTripper {
	return &policyTransport{base: base}
}

func NewHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: NewHTTPTransport(http.DefaultTransport.(*http.Transport)), Timeout: timeout}
}
