//go:build windows

package mcpbridge

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == Flag {
		if err := Run(os.Args[2]); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// 真实客户端按隔离市场清单启动同一 stdio 入口，检查握手及工具清单，不提交模型请求。
func checkCodexDiscovery(ctx context.Context, plugin string) error {
	cmd := exec.CommandContext(ctx, "codex", "app-server", "--listen", "stdio://", "--disable", "apps", "--enable", "plugins")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	defer func() { in.Close(); cmd.Wait() }()
	scan := bufio.NewScanner(out)
	scan.Buffer(make([]byte, 4096), 8<<20)
	rpc := func(id int, method string, params any) (json.RawMessage, error) {
		if err := json.NewEncoder(in).Encode(map[string]any{"id": id, "method": method, "params": params}); err != nil {
			return nil, err
		}
		for scan.Scan() {
			var reply struct {
				ID     int
				Result json.RawMessage
				Error  *struct{ Message string }
			}
			if json.Unmarshal(scan.Bytes(), &reply) != nil || reply.ID != id {
				continue
			}
			if reply.Error != nil {
				return nil, fmt.Errorf("%s failed: %s", method, reply.Error.Message)
			}
			return reply.Result, nil
		}
		return nil, errors.New("app-server 连接意外关闭")
	}
	if _, err = rpc(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "omnimail-test", "version": "1"}, "capabilities": map[string]bool{"experimentalApi": true}}); err != nil {
		return err
	}
	fmt.Fprintln(in, `{"method":"initialized"}`)
	data, err := rpc(2, "mcpServerStatus/list", map[string]any{"detail": "toolsAndAuthOnly"})
	if err != nil {
		return err
	}
	var servers struct {
		Data []struct {
			Name       string
			Tools      map[string]json.RawMessage
			ToolsError string
		}
	}
	if err = json.Unmarshal(data, &servers); err != nil {
		return err
	}
	for _, item := range servers.Data {
		if strings.Contains(item.Name, plugin) && item.ToolsError != "" {
			return fmt.Errorf("工具发现失败：%s", item.ToolsError)
		}
		if strings.Contains(item.Name, plugin) && len(item.Tools["list_accounts"]) > 0 && len(item.Tools["get_thread"]) == 0 && len(item.Tools["send_draft"]) == 0 {
			fmt.Println("app-server discovered plugin list_accounts")
			return nil
		}
	}
	return fmt.Errorf("未发现插件工具，返回 %d 个服务", len(servers.Data))
}
