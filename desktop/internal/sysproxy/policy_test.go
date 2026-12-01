package sysproxy

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"omnimail/internal/apperr"
)

func useTestPolicy(t *testing.T, p ProxyPolicy) {
	t.Helper()
	previous := GetActiveProxyPolicy()
	t.Cleanup(func() { SetActiveProxyPolicy(previous) })
	SetActiveProxyPolicy(p)
}

func TestOffIgnoresProxyAndExistingClientFollowsChanges(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")
	t.Setenv("NO_PROXY", "")
	useTestPolicy(t, ProxyPolicy{Mode: "off"})
	target, _ := url.Parse("https://example.invalid")
	if got, err := ResolveProxyURL(target); got != nil || err != nil {
		t.Fatalf("强制直连未绕过代理：%v %v", got, err)
	}
	client := NewHTTPClient(time.Second)
	req, _ := http.NewRequest(http.MethodGet, target.String(), nil)
	tr := client.Transport.(*policyTransport)
	direct := tr.transport()
	if direct.Proxy != nil {
		t.Fatal("HTTP 直连模式仍启用代理")
	}
	SetActiveProxyPolicy(ProxyPolicy{Mode: "custom", Protocol: "http", Address: ""})
	if tr.transport() == direct {
		t.Fatal("热更新不能复用旧连接池")
	}
	if _, err := client.Do(req); apperr.CodeOf(err) != apperr.CodeProxyUnreachable {
		t.Fatalf("HTTP 严格模式没有保留代理错误: %v", err)
	}
}

func TestCustomProxyNoDirectFallbackAndAllowsLoopback(t *testing.T) {
	observed := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		observed <- r.Method + " " + r.Host
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	u, _ := url.Parse(server.URL)
	t.Setenv("NO_PROXY", "*")
	useTestPolicy(t, ProxyPolicy{Mode: "custom", Protocol: "http", Address: u.Host})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn, route, err := DialTCPContext(ctx, nil, "192.0.2.1:443")
	if conn != nil || apperr.CodeOf(err) != apperr.CodeProxyUnreachable || route != TCPRoute("经代理 "+u.Host) {
		t.Fatalf("自定义模式应直接返回代理错误，实际 %v %s %v", conn, route, err)
	}
	if got := <-observed; got != "CONNECT 192.0.2.1:443" {
		t.Fatal(got)
	}
	if result := TestProxyConnectivity(ctx, GetActiveProxyPolicy()); result.OK || result.ErrorCode != apperr.CodeProxyUnreachable {
		t.Fatalf("握手失败不能报告测试成功：%+v", result)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	conn, route, err = DialTCPContext(ctx, nil, ln.Addr().String())
	if err != nil || route != TCPRouteDirect {
		t.Fatalf("OAuth 本机回环未保持直连: %v %v", route, err)
	}
	conn.Close()
}

func TestConnectivityTestNegotiatesSOCKS5WithProxyDNS(t *testing.T) {
	proxy, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	target := make(chan string, 1)
	go func() {
		conn, err := proxy.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		hello := make([]byte, 3)
		if _, err := io.ReadFull(conn, hello); err != nil || string(hello) != "\x05\x01\x00" {
			return
		}
		_, _ = conn.Write([]byte{5, 0})
		header := make([]byte, 5)
		if _, err := io.ReadFull(conn, header); err != nil || string(header[:4]) != "\x05\x01\x00\x03" {
			return
		}
		hostAndPort := make([]byte, int(header[4])+2)
		if _, err := io.ReadFull(conn, hostAndPort); err != nil || string(hostAndPort[len(hostAndPort)-2:]) != "\x01\xbb" {
			return
		}
		target <- string(hostAndPort[:len(hostAndPort)-2])
		_, _ = conn.Write([]byte{5, 0, 0, 1, 127, 0, 0, 1, 0, 0})
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	result := TestProxyConnectivity(ctx, ProxyPolicy{Mode: "custom", Protocol: "socks5", Address: proxy.Addr().String()})
	if !result.OK || result.Route != string(TCPRouteProxy) || len(target) != 1 || <-target != proxyTestHost {
		t.Fatalf("SOCKS5 未建立目标域名隧道: %+v", result)
	}
}
