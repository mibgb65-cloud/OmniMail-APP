//go:build windows

package mcpbridge

import (
	"net"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
	"path/filepath"
)

type fixtureProfile struct{ state profilemgr.BootstrapState }

func (b *fixtureProfile) ReadBootstrapState() profilemgr.BootstrapState { return b.state }
func (b *fixtureProfile) WriteBootstrapState(v profilemgr.BootstrapState) error {
	b.state = v
	return nil
}

func testMailbox(cwd string) (mcpserver.CreateClientKeyResponse, int, *profilemgr.Session, func(), error) {
	var empty mcpserver.CreateClientKeyResponse
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return empty, 0, nil, nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	boot := &fixtureProfile{state: profilemgr.BootstrapState{DataDir: filepath.Join(cwd, "mail-fixture"), Initialized: true, ActiveProfileID: "personal", LaunchBehavior: "last-profile"}}
	bus := events.NewBus()
	mgr := profilemgr.NewManager(boot, bus)
	srv := mcpserver.NewManager(mgr, nil, bus)
	mgr.RegisterHook(srv)
	cleanup := func() { srv.Close(); mgr.Close() }
	if err = mgr.InitStartup(); err != nil {
		cleanup()
		return empty, 0, nil, nil, err
	}
	enabled := true
	if _, err = mgr.UpdateAppSettings(config.AppSettingsPatch{McpEnabled: &enabled, McpPort: &port}); err != nil {
		cleanup()
		return empty, 0, nil, nil, err
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		cleanup()
		return empty, 0, nil, nil, err
	}
	key, err := mcpserver.CreateClientKey(sess.DB, sess.Meta.ID, mcpserver.CreateClientKeyRequest{Name: "client test", Transport: "mcp", AllAccounts: true, Scopes: []string{mcpserver.ScopeReadMeta}}, srv.EndpointURL(port))
	if err != nil {
		cleanup()
		return empty, 0, nil, nil, err
	}
	return key, port, sess, cleanup, nil
}
