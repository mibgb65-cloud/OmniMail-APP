package sysproxy

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

type bufferedConn struct {
	net.Conn
	br *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.br.Read(p)
}

// NewHTTPClient 创建支持环境变量与系统代理（HTTP/HTTPS/SOCKS5）的 HTTP 客户端。
func NewHTTPClient(timeout time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = func(req *http.Request) (*url.URL, error) {
		if req == nil {
			return nil, nil
		}
		return ResolveProxyURL(req.URL)
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
}

type TCPRoute string

const (
	TCPRouteDirect         TCPRoute = "直连"
	TCPRouteProxy          TCPRoute = "经代理隧道"
	TCPRouteDirectFallback TCPRoute = "代理失败后直连"
)

// DialTCPContext 优先通过配置的 HTTP CONNECT 或 SOCKS5 代理拨号，失败后直连，并报告实际路径。
func DialTCPContext(ctx context.Context, dialer *net.Dialer, targetAddr string) (net.Conn, TCPRoute, error) {
	targetURL := &url.URL{Scheme: "https", Host: targetAddr}
	proxyURL, err := ResolveProxyURL(targetURL)
	if err != nil {
		proxyURL = nil
	}
	return dialTCPWithProxy(ctx, dialer, targetAddr, proxyURL)
}

func dialTCPWithProxy(ctx context.Context, dialer *net.Dialer, targetAddr string, proxyURL *url.URL) (net.Conn, TCPRoute, error) {
	if dialer == nil {
		dialer = &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	}
	dialDirect := func(route TCPRoute) (net.Conn, TCPRoute, error) {
		conn, err := dialer.DialContext(ctx, "tcp", targetAddr)
		if err != nil {
			return nil, "", err
		}
		return conn, route, nil
	}
	if proxyURL == nil || proxyURL.Host == "" {
		return dialDirect(TCPRouteDirect)
	}

	var tunConn net.Conn
	var tunErr error
	switch strings.ToLower(proxyURL.Scheme) {
	case "http", "https":
		tunConn, tunErr = dialHTTPConnect(ctx, dialer, proxyURL, targetAddr)
	case "socks5", "socks5h", "socks":
		tunConn, tunErr = dialSOCKS5(ctx, dialer, proxyURL, targetAddr)
	default:
		return dialDirect(TCPRouteDirect)
	}
	if tunErr == nil {
		return tunConn, TCPRouteProxy, nil
	}
	if directConn, route, dErr := dialDirect(TCPRouteDirectFallback); dErr == nil {
		return directConn, route, nil
	}
	return nil, "", tunErr
}

func dialHTTPConnect(ctx context.Context, dialer *net.Dialer, proxyURL *url.URL, targetAddr string) (net.Conn, error) {
	proxyAddr := ensurePort(proxyURL.Host, proxyURL.Scheme)
	conn, err := dialer.DialContext(ctx, "tcp", proxyAddr)
	if err != nil {
		return nil, fmt.Errorf("连接系统代理失败 (%s): %w", proxyAddr, err)
	}
	if strings.EqualFold(proxyURL.Scheme, "https") {
		proxyHost, _, sErr := net.SplitHostPort(proxyAddr)
		if sErr != nil {
			proxyHost = proxyAddr
		}
		tlsProxy := tls.Client(conn, &tls.Config{ServerName: proxyHost, MinVersion: tls.VersionTLS12})
		if err := tlsProxy.HandshakeContext(ctx); err != nil {
			_ = conn.Close()
			return nil, err
		}
		conn = tlsProxy
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	} else {
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	}
	defer func() { _ = conn.SetDeadline(time.Time{}) }()

	var sb strings.Builder
	sb.WriteString("CONNECT ")
	sb.WriteString(targetAddr)
	sb.WriteString(" HTTP/1.1\r\nHost: ")
	sb.WriteString(targetAddr)
	sb.WriteString("\r\n")
	if auth := basicAuthHeader(proxyURL.User); auth != "" {
		sb.WriteString("Proxy-Authorization: ")
		sb.WriteString(auth)
		sb.WriteString("\r\n")
	}
	sb.WriteString("\r\n")

	if _, err := io.WriteString(conn, sb.String()); err != nil {
		_ = conn.Close()
		return nil, err
	}
	br := bufio.NewReaderSize(conn, 2048)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_ = conn.Close()
		return nil, fmt.Errorf("系统代理拒绝建立隧道: HTTP %d", resp.StatusCode)
	}
	if br.Buffered() > 0 {
		return &bufferedConn{Conn: conn, br: br}, nil
	}
	return conn, nil
}

func dialSOCKS5(ctx context.Context, dialer *net.Dialer, proxyURL *url.URL, targetAddr string) (net.Conn, error) {
	var auth *proxy.Auth
	if proxyURL.User != nil {
		pwd, _ := proxyURL.User.Password()
		auth = &proxy.Auth{User: proxyURL.User.Username(), Password: pwd}
	}
	proxyAddr := ensurePort(proxyURL.Host, "socks5")
	sd, err := proxy.SOCKS5("tcp", proxyAddr, auth, dialer)
	if err != nil {
		return nil, err
	}
	if cd, ok := sd.(proxy.ContextDialer); ok {
		return cd.DialContext(ctx, "tcp", targetAddr)
	}
	return sd.Dial("tcp", targetAddr)
}

func basicAuthHeader(u *url.Userinfo) string {
	if u == nil || u.Username() == "" {
		return ""
	}
	pwd, _ := u.Password()
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(u.Username()+":"+pwd))
}

func ensurePort(hostPort, scheme string) string {
	if _, _, err := net.SplitHostPort(hostPort); err == nil {
		return hostPort
	}
	switch strings.ToLower(scheme) {
	case "https":
		return net.JoinHostPort(strings.Trim(hostPort, "[]"), "443")
	case "socks5", "socks5h", "socks":
		return net.JoinHostPort(strings.Trim(hostPort, "[]"), "1080")
	default:
		return net.JoinHostPort(strings.Trim(hostPort, "[]"), "80")
	}
}
