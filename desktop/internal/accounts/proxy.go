package accounts

import (
	"context"
	"database/sql"
	"sync"

	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

type dbRouteRegistry struct {
	vault  *security.Vault
	gen    uint64
	routes map[string]*sysproxy.Route
}

var accountRoutes = struct {
	sync.Mutex
	byDB map[*sql.DB]*dbRouteRegistry
}{byDB: make(map[*sql.DB]*dbRouteRegistry)}

// RegisterProxyRoutes 将连接生命周期与凭据盒绑定到工作空间；未注册的测试库仍可安全运行。
func RegisterProxyRoutes(db *sql.DB, vault ...*security.Vault) {
	var v *security.Vault
	if len(vault) > 0 {
		v = vault[0]
	}
	var stale []*sysproxy.Route
	accountRoutes.Lock()
	if prev := accountRoutes.byDB[db]; prev != nil {
		for _, r := range prev.routes {
			stale = append(stale, r)
		}
	}
	accountRoutes.byDB[db] = &dbRouteRegistry{
		vault:  v,
		gen:    1,
		routes: make(map[string]*sysproxy.Route),
	}
	accountRoutes.Unlock()
	for _, r := range stale {
		r.Revoke()
	}
}

func ReleaseProxyRoutes(db *sql.DB) {
	var stale []*sysproxy.Route
	accountRoutes.Lock()
	if reg := accountRoutes.byDB[db]; reg != nil {
		for _, r := range reg.routes {
			stale = append(stale, r)
		}
		delete(accountRoutes.byDB, db)
	}
	accountRoutes.Unlock()
	for _, r := range stale {
		r.Revoke()
	}
}

func registeredVault(db *sql.DB) *security.Vault {
	accountRoutes.Lock()
	defer accountRoutes.Unlock()
	if reg := accountRoutes.byDB[db]; reg != nil {
		return reg.vault
	}
	return nil
}

func ContextWithProxy(ctx context.Context, db *sql.DB, id string) (context.Context, error) {
	r, err := routeForContext(ctx, db, id)
	return sysproxy.WithRoute(ctx, r), err
}

func routeForContext(ctx context.Context, db *sql.DB, id string) (*sysproxy.Route, error) {
	r, err := AccountRoute(db, id)
	if err != nil {
		return nil, err
	}
	if previous := sysproxy.RouteFromContext(ctx); previous != nil {
		// 同一投递操作不能在配置更新后混用新旧路由。
		if previous != r && previous.IsRevoked() {
			return nil, context.Canceled
		}
	}
	return r, nil
}

func AccountRoute(db *sql.DB, id string) (*sysproxy.Route, error) {
	for attempt := 0; attempt < 4; attempt++ {
		accountRoutes.Lock()
		reg := accountRoutes.byDB[db]
		var snapGen uint64
		var vault *security.Vault
		if reg != nil {
			if r := reg.routes[id]; r != nil {
				accountRoutes.Unlock()
				return r, nil
			}
			snapGen = reg.gen
			vault = reg.vault
		}
		accountRoutes.Unlock()

		p, err := LoadProxyRuntime(db, vault, id)
		if err != nil {
			return nil, err
		}
		candidate := &sysproxy.Route{Proxy: p}
		if reg == nil {
			return candidate, nil
		}

		accountRoutes.Lock()
		cur := accountRoutes.byDB[db]
		if cur != reg {
			accountRoutes.Unlock()
			return candidate, nil
		}
		if existing := cur.routes[id]; existing != nil {
			accountRoutes.Unlock()
			return existing, nil
		}
		if cur.gen == snapGen {
			cur.routes[id] = candidate
			accountRoutes.Unlock()
			return candidate, nil
		}
		accountRoutes.Unlock()
	}
	p, err := LoadProxyRuntime(db, registeredVault(db), id)
	if err != nil {
		return nil, err
	}
	return &sysproxy.Route{Proxy: p}, nil
}

func RevokeProxy(db *sql.DB, id string) {
	var old *sysproxy.Route
	accountRoutes.Lock()
	if reg := accountRoutes.byDB[db]; reg != nil {
		reg.gen++
		old = reg.routes[id]
		delete(reg.routes, id)
	}
	accountRoutes.Unlock()
	if old != nil {
		old.Revoke()
	}
}

// RevokeInheritedProxies 在工作空间级代理变更时，仅撤销跟随工作空间的账户旧连接，保持专用代理与直连账户不断连。
func RevokeInheritedProxies(db *sql.DB) {
	var stale []*sysproxy.Route
	accountRoutes.Lock()
	if reg := accountRoutes.byDB[db]; reg != nil {
		reg.gen++
		for id, r := range reg.routes {
			if !r.Proxy.HasOverride() {
				stale = append(stale, r)
				delete(reg.routes, id)
			}
		}
	}
	accountRoutes.Unlock()
	for _, r := range stale {
		r.Revoke()
	}
}

func InheritedAccountIDs(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`SELECT a.id FROM accounts a LEFT JOIN account_proxies p ON p.account_id = a.id WHERE p.account_id IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
