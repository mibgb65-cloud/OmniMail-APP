package agentharness

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// 目录只返回服务名、工具标识和可读标题。连接配置和调用参数保留在 CLI 内。
type McpServerInfo struct {
	Name   string        `json:"name"`
	Status string        `json:"status"`
	Tools  []McpToolInfo `json:"tools"`
}
type McpToolInfo struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}
type mcpStatusPage struct {
	Data []struct {
		Name, RuntimeStatus, ToolsError string
		Tools                           map[string]struct{ Name, Title string }
	}
	NextCursor string
}

func validMcpName(value string) bool {
	return value != "" && len(value) <= 160 && utf8.ValidString(value) && strings.IndexFunc(value, func(c rune) bool {
		return !(unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune(".-_:/", c))
	}) < 0
}

func collectMcpServers(fetch func(map[string]any, *mcpStatusPage) error) ([]McpServerInfo, error) {
	result := []McpServerInfo{}
	for cursor, seen := "", map[string]bool{}; !seen[cursor]; {
		if len(seen) >= 16 {
			return nil, ErrProtocolFailed
		}
		seen[cursor] = true
		params := map[string]any{"limit": 100, "detail": "toolsAndAuthOnly"}
		if cursor != "" {
			params["cursor"] = cursor
		}
		var page mcpStatusPage
		if err := fetch(params, &page); err != nil {
			return nil, err
		}
		for _, server := range page.Data {
			if !validMcpName(server.Name) {
				continue
			}
			info := McpServerInfo{Name: server.Name, Status: server.RuntimeStatus, Tools: []McpToolInfo{}}
			switch info.Status {
			case "starting", "connected", "failed", "cancelled", "authenticationRequired", "disabled", "notStarted":
			default:
				info.Status = "unknown"
			}
			if server.ToolsError != "" {
				info.Status = "failed"
			}
			for key, tool := range server.Tools {
				name := firstNonEmpty(tool.Name, key)
				if !validMcpName(name) {
					continue
				}
				title := strings.TrimSpace(tool.Title)
				if len(title) > 180 || strings.IndexFunc(title, unicode.IsControl) >= 0 {
					title = ""
				}
				info.Tools = append(info.Tools, McpToolInfo{Name: name, Title: title})
			}
			sort.Slice(info.Tools, func(i, j int) bool { return info.Tools[i].Name < info.Tools[j].Name })
			result = append(result, info)
		}
		if page.NextCursor == "" {
			return result, nil
		}
		cursor = page.NextCursor
	}
	return nil, ErrProtocolFailed
}

func (d *CodexDriver) ListMcpServers(ctx context.Context, mode, profileDir, kb string) ([]McpServerInfo, error) {
	var servers []McpServerInfo
	err := d.withWorkspace(ctx, mode, profileDir, kb, func(rpc *stdioRPC, _ string) error {
		var err error
		servers, err = collectMcpServers(func(params map[string]any, page *mcpStatusPage) error {
			return rpc.call("mcpServerStatus/list", params, false, page, nil)
		})
		return err
	})
	return servers, err
}

// 运行中复用本轮线程。由 RunTurn 的读循环转交响应，避免与补充指令抢读。
func (c *codexControl) listMcpServers(ctx context.Context) ([]McpServerInfo, error) {
	return collectMcpServers(func(params map[string]any, page *mcpStatusPage) error {
		c.mu.Lock()
		if c.closed || ctx.Err() != nil {
			c.mu.Unlock()
			return ErrInterrupted
		}
		c.next++
		id := "omni-mcp-" + strconv.Itoa(c.next)
		response := make(chan rpcEnvelope, 1)
		if c.catalogs == nil {
			c.catalogs = map[string]chan rpcEnvelope{}
		}
		c.catalogs[id] = response
		c.mu.Unlock()
		defer func() { c.mu.Lock(); delete(c.catalogs, id); c.mu.Unlock() }()
		params["threadId"] = c.threadID
		if err := c.rpc.sendRaw(map[string]any{"id": id, "method": "mcpServerStatus/list", "params": params}); err != nil {
			return err
		}
		select {
		case msg, ok := <-response:
			if !ok {
				return ErrInterrupted
			}
			if len(msg.Error) > 0 && string(msg.Error) != "null" || json.Unmarshal(msg.Result, page) != nil {
				return ErrProtocolFailed
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
}
