package mcpbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/mcpserver"
)

func TestBridgeSessionAndRevocation(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/mcp" || r.Header.Get("Authorization") != "Bearer example-test-only" {
			t.Error("请求未绑定本机服务")
		}
		if calls > 1 && r.Header.Get(mcpserver.HeaderSessionID) != "abc" {
			t.Error("会话没有延续")
		}
		switch calls {
		case 1:
			w.Header().Set(mcpserver.HeaderSessionID, "abc")
			fmt.Fprintln(w, `{"jsonrpc":"2.0","id":1,"result":{}}`)
		case 2:
			w.WriteHeader(http.StatusAccepted)
		case 3:
			fmt.Fprintln(w, `{"jsonrpc":"2.0","id":"t","result":{"tools":[{"name":"list_accounts"}]}}`)
		default:
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintln(w, "do not forward")
		}
	}))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":"t","method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/list"}`)
	var out bytes.Buffer
	if err := forward(context.Background(), connection{Port: port, Token: "example-test-only"}, "", input, &out); err != nil {
		t.Fatal(err)
	}
	body := out.String()
	if calls != 4 || strings.Count(body, "\n") != 3 || !strings.Contains(body, "list_accounts") || !strings.Contains(body, "401") || strings.Contains(body, "example-test-only") || strings.Contains(body, "do not forward") {
		t.Fatal("桥接协议或撤销处理错误")
	}
}

func TestMarketplaceMatchesBridge(t *testing.T) {
	base := filepath.Join(t.TempDir(), "test local")
	id := "mcpcli-100-123456789a"
	launch := Launch{Command: filepath.Join(base, "test folder", "OmniMail"), Args: []string{Flag, id}}
	dir, plugin, err := writeMarketplace(base, id, launch)
	if err != nil {
		t.Fatal(err)
	}
	if dir != base || plugin != "omnimail-123456789a@omnimail-123456789a-local" {
		t.Fatal("插件身份异常")
	}
	data, err := os.ReadFile(filepath.Join(base, "plugins", "omnimail-123456789a", ".mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	var payload struct{ McpServers map[string]Launch }
	if json.Unmarshal(data, &payload) != nil || payload.McpServers["omnimail-123456789a"].Command != launch.Command || bytes.Contains(data, []byte("Authorization")) {
		t.Fatal("插件配置不符合本地 stdio 协议")
	}
	if _, err = root("../test"); err == nil {
		t.Fatal("连接标识校验失败")
	}
	if err := forward(t.Context(), connection{}, "", strings.NewReader("bad\n"), io.Discard); err == nil {
		t.Fatal("无效消息未被拒绝")
	}
}
