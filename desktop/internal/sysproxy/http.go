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
	active   *http.Transport
	selected ProxyPolicy
}

func (t *policyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return t.transport().RoundTrip(req)
}

func (t *policyTransport) transport() *http.Transport {
	t.mu.Lock()
	defer t.mu.Unlock()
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
