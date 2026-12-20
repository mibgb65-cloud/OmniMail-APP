package mcpserver

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestExternalBusinessCatalogMatchesInvocation(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	session, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, session.DB)
	key, err := CreateClientKey(session.DB, session.Meta.ID, CreateClientKeyRequest{Name: "business", Preset: "generic", AllAccounts: true, Transport: TransportMCP, Scopes: []string{ScopeReadBusiness}}, mgr.GetStatus().EndpointURL)
	if err != nil {
		t.Fatal(err)
	}
	url := mgr.GetStatus().EndpointURL
	catalog, failed := callMcpTool(t, url, key.PlainToken, "list_business_resources", map[string]any{})
	if failed {
		t.Fatal(catalog)
	}
	for _, resource := range []string{"contacts", "calendar", "todos", "drafts", "folders", "agent_sessions", "accounts"} {
		if strings.Contains(catalog, `"resource":"`+resource+`"`) {
			t.Fatalf("错误展示了 %s", resource)
		}
		if _, bad := callMcpTool(t, url, key.PlainToken, "read_business_data", map[string]any{"resource": resource}); !bad {
			t.Fatalf("错误允许直接读取 %s", resource)
		}
	}
	if _, bad := callMcpTool(t, url, key.PlainToken, "read_business_data", map[string]any{"resource": "rules"}); bad {
		t.Fatal("应允许读取业务规则")
	}
}

func TestRevokeCancelsActiveReads(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	session, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	_, key, _, done, err := mgr.IssueInternalAgentLease(session, "codex")
	if err != nil {
		t.Fatal(err)
	}
	lease, ok := mgr.authenticateEphemeralToken(key)
	if !ok {
		t.Fatal("缺少会话授权")
	}
	g := GuardContext{Session: session, InternalLease: lease}
	cleanup := g.bindRequest(context.Background())
	defer cleanup()
	done()
	select {
	case <-g.context().Done():
	case <-time.After(time.Second):
		t.Fatal("回合结束后仍在读取")
	}
	if session.Ctx.Err() != nil {
		t.Fatal("终止单轮不应终止工作空间")
	}
}
