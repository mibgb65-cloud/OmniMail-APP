package sysproxy

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestDialTCPReportsActualSuccessfulRoute(t *testing.T) {
	direct, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer direct.Close()
	for _, tc := range []struct {
		status int
		want   TCPRoute
	}{
		{0, TCPRouteDirect},
		{http.StatusOK, TCPRouteProxy},
		{http.StatusBadGateway, TCPRouteDirectFallback},
	} {
		t.Run(string(tc.want), func(t *testing.T) {
			var proxyURL *url.URL
			if tc.status != 0 {
				proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodConnect {
						t.Error("应使用 HTTP CONNECT 建立隧道")
					}
					w.Header().Set("Content-Length", "0")
					w.WriteHeader(tc.status)
				}))
				defer proxyServer.Close()
				proxyURL, _ = url.Parse(proxyServer.URL)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			conn, route, err := dialTCPWithProxy(ctx, nil, direct.Addr().String(), proxyURL)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if route != tc.want {
				t.Fatalf("期望 %q，实际 %q", tc.want, route)
			}
		})
	}
}
