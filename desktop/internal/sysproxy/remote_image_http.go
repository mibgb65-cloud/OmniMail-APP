package sysproxy

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"omnimail/internal/config"
)

// NewRemoteImageHTTPClient 为受控外链图片转发创建客户端：
// - https:// 与 SOCKS5 复用标准隧道；
// - 明文 http:// 在 HTTP/HTTPS 代理下使用标准代理转发（避免 CONNECT :80 被 Squid/Tinyproxy 拒绝）；
// - 直连分支在拨号前解析并校验所有目标 IP，阻断 DNS Rebinding 访问本机或内网。
func NewRemoteImageHTTPClient(ctx context.Context, timeout time.Duration, checkIP func(net.IP) error) *http.Client {
	return &http.Client{
		Transport: &remoteImageTransport{
			account: accountProxyFromContext(ctx),
			route:   RouteFromContext(ctx),
			checkIP: checkIP,
		},
		Timeout: timeout,
	}
}

type remoteImageTransport struct {
	account config.AccountProxy
	route   *Route
	checkIP func(net.IP) error
}

func (t *remoteImageTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.route.check(); err != nil {
		return nil, err
	}
	proxyURL, strict, err := t.resolveProxyForURL(req.URL)
	if err != nil {
		return nil, err
	}
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.ResponseHeaderTimeout = 15 * time.Second
	base.MaxIdleConns = 8
	base.DisableKeepAlives = true
	base.Proxy = nil
	base.DialTLSContext, base.DialTLS = nil, nil

	if proxyURL != nil && strings.EqualFold(req.URL.Scheme, "http") &&
		(strings.EqualFold(proxyURL.Scheme, "http") || strings.EqualFold(proxyURL.Scheme, "https")) {
		base.Proxy = http.ProxyURL(proxyURL)
		base.DialContext = func(dCtx context.Context, _, _ string) (net.Conn, error) {
			return t.dialHTTPProxyEndpoint(dCtx, proxyURL, strict)
		}
		resp, rtErr := base.RoundTrip(req)
		if rtErr == nil && resp != nil && resp.StatusCode == http.StatusProxyAuthRequired {
			_ = resp.Body.Close()
			return nil, proxyStatusErr(http.StatusProxyAuthRequired)
		}
		return resp, rtErr
	}

	base.DialContext = func(dCtx context.Context, _, addr string) (net.Conn, error) {
		if proxyURL == nil {
			return t.dialCheckedDirect(dCtx, addr)
		}
		if err := t.route.check(); err != nil {
			return nil, err
		}
		rCtx, stop := t.route.dialContext(dCtx)
		defer stop()
		// 统一先经严格代理拨号；仅在非严格系统代理失败时回退至受 IP 校验保护的直连，防止绕过 SSRF 检查。
		conn, _, dErr := dialTunnel(rCtx, nil, addr, proxyURL, true)
		if dErr != nil && !strict {
			if directConn, directErr := t.dialCheckedDirect(dCtx, addr); directErr == nil {
				return directConn, nil
			}
		}
		return t.route.track(conn, dErr)
	}
	return base.RoundTrip(req)
}

func (t *remoteImageTransport) resolveProxyForURL(target *url.URL) (*url.URL, bool, error) {
	if t.account.IsDedicated() {
		u, err := resolveAccountProxy(t.account)
		return u, true, err
	}
	if t.account.IsDirect() {
		return nil, true, nil
	}
	pol := GetActiveProxyPolicy()
	u, err := resolvePolicy(target, pol)
	return u, pol.Mode == config.ProxyModeCustom, err
}

func (t *remoteImageTransport) dialHTTPProxyEndpoint(ctx context.Context, proxyURL *url.URL, strict bool) (net.Conn, error) {
	if err := t.route.check(); err != nil {
		return nil, err
	}
	rCtx, stop := t.route.dialContext(ctx)
	defer stop()
	proxyAddr := ensurePort(proxyURL.Host, proxyURL.Scheme)
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(rCtx, "tcp", proxyAddr)
	if err == nil && strings.EqualFold(proxyURL.Scheme, "https") {
		host, _, sErr := net.SplitHostPort(proxyAddr)
		if sErr != nil {
			host = proxyAddr
		}
		tlsConn := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
		if hErr := tlsConn.HandshakeContext(rCtx); hErr != nil {
			_ = conn.Close()
			conn, err = nil, hErr
		} else {
			conn = tlsConn
		}
	}
	if err != nil && strict {
		err = proxyUnavailable(err)
	}
	return t.route.track(conn, err)
}

func (t *remoteImageTransport) dialCheckedDirect(ctx context.Context, addr string) (net.Conn, error) {
	if err := t.route.check(); err != nil {
		return nil, err
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	rCtx, stop := t.route.dialContext(ctx)
	defer stop()
	ips, err := net.DefaultResolver.LookupIPAddr(rCtx, host)
	if err != nil || len(ips) == 0 {
		if err == nil {
			err = errors.New("无法解析图片主机地址")
		}
		return nil, err
	}
	if t.checkIP != nil {
		for _, ip := range ips {
			if err := t.checkIP(ip.IP); err != nil {
				return nil, err
			}
		}
	}
	ordered := orderDialIPs(ips)
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	var lastErr error
	for _, ip := range ordered {
		conn, dErr := dialer.DialContext(rCtx, "tcp", net.JoinHostPort(ip.IP.String(), port))
		if dErr == nil {
			return t.route.track(conn, nil)
		}
		lastErr = dErr
		if rCtx.Err() != nil {
			break
		}
	}
	return t.route.track(nil, lastErr)
}

func orderDialIPs(ips []net.IPAddr) []net.IPAddr {
	if len(ips) <= 1 {
		return ips
	}
	out := make([]net.IPAddr, 0, len(ips))
	for _, ip := range ips {
		if ip.IP.To4() != nil {
			out = append(out, ip)
		}
	}
	for _, ip := range ips {
		if ip.IP.To4() == nil {
			out = append(out, ip)
		}
	}
	return out
}
