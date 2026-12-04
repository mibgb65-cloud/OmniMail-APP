package sysproxy

import (
	"context"
	"net"
	"sync"

	"omnimail/internal/config"
	"omnimail/internal/security"
)

// Route 代表某个账户当前配置的生命周期，而非一次请求的超时。
// 重新配置时关闭仍在使用的连接，旧客户端也不得重新连接。
type Route struct {
	Proxy config.AccountProxy
	mu    sync.Mutex
	dead  bool
	open  map[*routedConn]struct{}
	life  context.Context
	stop  context.CancelFunc
}

type routeKey struct{}

func WithRoute(ctx context.Context, r *Route) context.Context {
	if r == nil {
		return ctx
	}
	return WithAccountProxy(context.WithValue(ctx, routeKey{}, r), r.Proxy)
}

func RouteFromContext(ctx context.Context) *Route {
	r, _ := ctx.Value(routeKey{}).(*Route)
	return r
}

func (r *Route) Dedicated() bool {
	return r != nil && r.Proxy.IsDedicated()
}

func (r *Route) HasOverride() bool {
	return r != nil && r.Proxy.HasOverride()
}

func (r *Route) IsRevoked() bool { return r.check() != nil }

func (r *Route) check() error {
	if r != nil {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.dead {
			return context.Canceled
		}
	}
	return nil
}

func (r *Route) dialContext(ctx context.Context) (context.Context, func()) {
	if r == nil {
		return ctx, func() {}
	}
	r.mu.Lock()
	if r.life == nil {
		r.life, r.stop = context.WithCancel(context.Background())
	}
	life, dead := r.life, r.dead
	r.mu.Unlock()
	dialCtx, cancel := context.WithCancel(ctx)
	if dead {
		cancel()
	}
	stop := context.AfterFunc(life, cancel)
	return dialCtx, func() { stop(); cancel() }
}

func (r *Route) track(c net.Conn, err error) (net.Conn, error) {
	if err != nil || r == nil {
		return c, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.dead {
		_ = c.Close()
		return nil, context.Canceled
	}
	if r.open == nil {
		r.open = make(map[*routedConn]struct{})
	}
	wrapped := &routedConn{Conn: c, route: r}
	r.open[wrapped] = struct{}{}
	return wrapped, nil
}

func (r *Route) Revoke() {
	r.mu.Lock()
	r.dead = true
	old := r.open
	r.open = nil
	if r.stop != nil {
		r.stop()
	}
	r.mu.Unlock()
	for c := range old {
		_ = c.Close()
	}
}

type routedConn struct {
	net.Conn
	route *Route
}

func (c *routedConn) Close() error {
	c.route.mu.Lock()
	delete(c.route.open, c)
	c.route.mu.Unlock()
	return c.Conn.Close()
}

func dialForContext(ctx context.Context, dialer *net.Dialer, targetAddr string) (net.Conn, TCPRoute, error) {
	p := accountProxyFromContext(ctx)
	if p.IsDedicated() {
		u, err := resolveAccountProxy(p)
		if err != nil {
			return nil, TCPRouteProxy, err
		}
		conn, route, err := dialTunnel(ctx, dialer, targetAddr, u, true)
		if route == TCPRouteProxy && u != nil {
			route = TCPRoute("经专用代理 " + security.RedactSensitive(ensurePort(u.Host, u.Scheme)))
		}
		return conn, route, err
	}
	if p.IsDirect() {
		return dialTunnel(ctx, dialer, targetAddr, nil, true)
	}
	return dialWithPolicy(ctx, dialer, targetAddr, GetActiveProxyPolicy())
}
