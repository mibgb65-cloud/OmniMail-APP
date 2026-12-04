package sysproxy

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/proxy"

	"omnimail/internal/apperr"
)

type bufferedConn struct {
	net.Conn
	br *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.br.Read(p)
}

type TCPRoute string

const (
	TCPRouteDirect         TCPRoute = "直连"
	TCPRouteProxy          TCPRoute = "经代理隧道"
	TCPRouteDirectFallback TCPRoute = "代理失败后直连"
)

// DialTCPContext 优先使用当前操作的账户策略，未指定时仍沿用工作空间策略。
func DialTCPContext(ctx context.Context, dialer *net.Dialer, targetAddr string) (net.Conn, TCPRoute, error) {
	active := RouteFromContext(ctx)
	if err := active.check(); err != nil {
		return nil, "", err
	}
	ctx, stop := active.dialContext(ctx)
	defer stop()
	conn, route, err := dialForContext(ctx, dialer, targetAddr)
	conn, err = active.track(conn, err)
	return conn, route, err
}

func dialTCPWithProxy(ctx context.Context, dialer *net.Dialer, targetAddr string, proxyURL *url.URL) (net.Conn, TCPRoute, error) {
	return dialTunnel(ctx, dialer, targetAddr, proxyURL, false)
}

func dialTunnel(ctx context.Context, dialer *net.Dialer, targetAddr string, proxyURL *url.URL, strict bool) (net.Conn, TCPRoute, error) {
	if strings.ContainsAny(targetAddr, `/\@?#`) || strings.ContainsFunc(targetAddr, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return nil, "", errors.New("目标地址格式无效")
	}
	if dialer == nil {
		dialer = &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	}
	dialDirect := func(route TCPRoute) (net.Conn, TCPRoute, error) {
		conn, err := dialer.DialContext(ctx, "tcp", targetAddr)
		return conn, route, err
	}
	if proxyURL == nil || proxyURL.Host == "" {
		return dialDirect(TCPRouteDirect)
	}

	proxyCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var tunConn net.Conn
	var tunErr error
	switch strings.ToLower(proxyURL.Scheme) {
	case "http", "https":
		tunConn, tunErr = dialHTTPConnect(proxyCtx, dialer, proxyURL, targetAddr)
	case "socks5", "socks5h", "socks":
		tunConn, tunErr = dialSOCKS5(proxyCtx, dialer, proxyURL, targetAddr)
	default:
		if strict {
			return nil, TCPRouteProxy, proxyUnavailable(errors.New("代理协议不受支持"))
		}
		return dialDirect(TCPRouteDirect)
	}
	if tunErr == nil {
		return tunConn, TCPRouteProxy, nil
	}
	if strict {
		if apperr.CodeOf(tunErr) != "" {
			return nil, TCPRouteProxy, tunErr
		}
		return nil, TCPRouteProxy, proxyUnavailable(tunErr)
	}
	if directConn, route, dErr := dialDirect(TCPRouteDirectFallback); dErr == nil {
		return directConn, route, nil
	}
	return nil, TCPRouteDirectFallback, tunErr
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
	deadline := time.Now().Add(10 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)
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
	if resp.StatusCode != http.StatusOK {
		_ = conn.Close()
		_ = resp.Body.Close()
		return nil, proxyStatusErr(resp.StatusCode)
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
	sd, err := proxy.SOCKS5("tcp", ensurePort(proxyURL.Host, "socks5"), auth, dialer)
	if err != nil {
		return nil, wrapSOCKS5Err(err)
	}
	if cd, ok := sd.(proxy.ContextDialer); ok {
		c, dErr := cd.DialContext(ctx, "tcp", targetAddr)
		return c, wrapSOCKS5Err(dErr)
	}
	c, dErr := sd.Dial("tcp", targetAddr)
	return c, wrapSOCKS5Err(dErr)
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
