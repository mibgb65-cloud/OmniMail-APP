package sysproxy

import (
	"context"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func TestAccountRoutesFailClosedAndStayIsolated(t *testing.T) {
	useTestPolicy(t, ProxyPolicy{Mode: config.ProxyModeOff})
	t.Setenv("NO_PROXY", "*")
	var reached atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	proxyTarget := target.Listener.Addr().String()
	var tunnels atomic.Int32
	var online atomic.Bool
	// 保留同一代理地址来模拟停止和恢复，不需要抢占或重新绑定端口。
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !online.Load() {
			http.Error(w, "offline", http.StatusServiceUnavailable)
			return
		}
		serveAccountTunnel(w, r, proxyTarget, &tunnels)
	}))
	defer proxy.Close()

	a := &Route{Proxy: config.AccountProxy{Mode: config.ProxyModeCustom, Protocol: "http", Address: proxy.Listener.Addr().String()}}
	b := &Route{Proxy: config.AccountProxy{Mode: config.AccountProxyInherit}}
	base := context.Background()
	ca := NewHTTPClientForContext(WithRoute(base, a), time.Second)
	cb := NewHTTPClientForContext(WithRoute(base, b), time.Second)
	defer ca.CloseIdleConnections()
	defer cb.CloseIdleConnections()
	fetch := func(c *http.Client) error {
		res, err := c.Get(target.URL)
		if err == nil {
			err = res.Body.Close()
		}
		return err
	}
	online.Store(false)
	results := make(chan error, 1)
	go func() { results <- fetch(cb) }()
	if err := fetch(ca); apperr.CodeOf(err) != apperr.CodeProxyUnreachable {
		t.Fatalf("专用 HTTP 代理离线应阻断: %v", err)
	}
	if conn, _, err := DialTCPContext(WithRoute(base, a), nil, proxyTarget); conn != nil || apperr.CodeOf(err) != apperr.CodeProxyUnreachable {
		t.Fatalf("专用 TCP 代理离线应阻断: %v, %v", conn, err)
	}
	if err := <-results; err != nil || reached.Load() != 1 || tunnels.Load() != 0 {
		t.Fatalf("只允许继承账户访问目标: err=%v, reached=%d, tunnels=%d", err, reached.Load(), tunnels.Load())
	}
	online.Store(true)
	if err := fetch(ca); err != nil || reached.Load() != 2 || tunnels.Load() != 1 {
		t.Fatalf("代理恢复后应通过隧道访问: err=%v, reached=%d, tunnels=%d", err, reached.Load(), tunnels.Load())
	}
	conn, _, err := DialTCPContext(WithRoute(base, a), nil, proxyTarget)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	a.Revoke()
	if _, err := conn.Write([]byte("GET / HTTP/1.0\r\n\r\n")); err == nil {
		t.Fatal("变更代理后旧 TCP 连接仍可写")
	}
	if err := fetch(ca); err == nil {
		t.Fatal("变更代理后旧 HTTP 连接池仍可用")
	}
	if err := fetch(cb); err != nil || reached.Load() != 3 {
		t.Fatalf("另一个账户仍应可用: err=%v, reached=%d", err, reached.Load())
	}
}

func serveAccountTunnel(w http.ResponseWriter, r *http.Request, target string, tunnels *atomic.Int32) {
	if r.Method != http.MethodConnect || r.Host != target {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	upstream, err := net.DialTimeout("tcp", target, time.Second)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer upstream.Close()
	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	tunnels.Add(1)
	_, _ = rw.WriteString("HTTP/1.1 200 Connection established\r\n\r\n")
	if err := rw.Flush(); err != nil {
		return
	}
	go func() {
		_, _ = io.Copy(upstream, rw)
		_ = upstream.Close()
	}()
	_, _ = io.Copy(conn, upstream)
}

func TestAccountProxyDirectBypassAndProxyAuth(t *testing.T) {
	// 工作空间设置坏掉的全局自定义代理，验证单账户 mode=off 可强制直连绕过全局代理
	useTestPolicy(t, ProxyPolicy{Mode: config.ProxyModeCustom, Protocol: "http", Address: "127.0.0.1:1"})
	var directReached atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		directReached.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()

	directRoute := &Route{Proxy: config.AccountProxy{Mode: config.ProxyModeOff}}
	directCli := NewHTTPClientForContext(WithRoute(context.Background(), directRoute), time.Second)
	defer directCli.CloseIdleConnections()
	resp, err := directCli.Get(target.URL)
	if err != nil {
		t.Fatalf("强制直连账户应绕过损坏的全局代理: %v", err)
	}
	_ = resp.Body.Close()

	// 验证 HTTP CONNECT 代理鉴权与 407 识别，以及 PreflightAccountProxy 预检拦截
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("u1:p1"))
	var tunnels atomic.Int32
	authProxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Authorization") != wantAuth {
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		serveAccountTunnel(w, r, target.Listener.Addr().String(), &tunnels)
	}))
	defer authProxy.Close()

	badAuth := config.AccountProxy{Mode: config.ProxyModeCustom, Protocol: "http", Address: authProxy.Listener.Addr().String(), Username: "u1", Password: "wrong"}
	if err := PreflightAccountProxy(context.Background(), badAuth, target.Listener.Addr().String()); apperr.CodeOf(err) != apperr.CodeProxyUnreachable {
		t.Fatalf("错误代理密码应在预检阶段返回 CodeProxyUnreachable: %v", err)
	}
	goodAuth := badAuth
	goodAuth.Password = "p1"
	if err := PreflightAccountProxy(context.Background(), goodAuth, target.Listener.Addr().String()); err != nil {
		t.Fatalf("正确代理密码应通过预检: %v", err)
	}
}
