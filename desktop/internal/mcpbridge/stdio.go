package mcpbridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"omnimail/internal/mcpserver"
)

// 先于 Wails 单实例入口运行。每个客户端持有独立的 HTTP 会话，授权检查仍由桌面端完成。
func Run(id string) error {
	link, err := loadConnection(id)
	if err != nil {
		return err
	}
	return forward(context.Background(), link, id, os.Stdin, os.Stdout)
}

func forward(ctx context.Context, link connection, id string, input io.Reader, output io.Writer) error {
	client := http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	endpoint := fmt.Sprintf("http://127.0.0.1:%d/mcp", link.Port)
	session := ""
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 65536), mcpserver.MaxRequestBodyBytes+1)
	enc := json.NewEncoder(output)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var msg struct {
			ID     json.RawMessage
			Method string
		}
		if json.Unmarshal(line, &msg) != nil || msg.Method == "" {
			return errors.New("无效的 MCP 消息")
		}
		if id != "" {
			fresh, err := loadConnection(id)
			if err != nil {
				return err
			}
			if fresh.Port != link.Port {
				session = ""
				endpoint = fmt.Sprintf("http://127.0.0.1:%d/mcp", fresh.Port)
			}
			link = fresh
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(line))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Authorization", "Bearer "+link.Token)
		if session != "" {
			req.Header.Set(mcpserver.HeaderSessionID, session)
		}
		resp, err := client.Do(req)
		var reply json.RawMessage
		var problem string
		if err != nil {
			problem = "启动 OmniMail 并检查本地 MCP 服务"
		} else {
			if resp.StatusCode == http.StatusOK {
				if msg.Method == "initialize" {
					session = resp.Header.Get(mcpserver.HeaderSessionID)
				}
				if json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&reply) != nil {
					problem = "MCP 返回内容不完整"
				}
			} else if resp.StatusCode != http.StatusAccepted {
				problem = fmt.Sprintf("连接 OmniMail MCP 失败（HTTP %d），请检查授权、工作空间和服务状态", resp.StatusCode)
			}
			resp.Body.Close()
		}
		if len(msg.ID) == 0 {
			continue
		}
		if problem != "" || len(reply) == 0 {
			if problem == "" {
				problem = "未收到 MCP 响应"
			}
			err = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": msg.ID, "error": map[string]any{"code": -32000, "message": problem}})
		} else {
			err = enc.Encode(reply)
		}
		if err != nil {
			return err
		}
	}
	return scanner.Err()
}
