package agentharness

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func codexProbeArgs() []string {
	return []string{
		"app-server", "--listen", "stdio://",
		"-c", `web_search="disabled"`,
		"-c", "mcp_servers={}",
		"--disable", "shell_tool", "--disable", "apps", "--disable", "plugins",
		"--disable", "browser_use", "--disable", "computer_use",
	}
}

func codexTurnArgs(endpointURL string, extraDisableMcp []string) []string {
	args := []string{
		"app-server", "--listen", "stdio://",
		"-c", `web_search="disabled"`,
		"-c", fmt.Sprintf("mcp_servers.omnimail.url=%q", endpointURL),
		"-c", fmt.Sprintf("mcp_servers.omnimail.bearer_token_env_var=%q", bearerEnvVarName),
		"-c", `mcp_servers.omnimail.default_tools_approval_mode="auto"`,
	}
	for _, name := range extraDisableMcp {
		args = append(args, "-c", fmt.Sprintf("mcp_servers.%s.enabled=false", formatTomlMcpKey(name)))
	}
	return append(args,
		"--disable", "shell_tool", "--disable", "apps", "--disable", "plugins",
		"--disable", "browser_use", "--disable", "computer_use", "--disable", "hooks",
	)
}

func codexEnsureThread(rpc *stdioRPC, req TurnRequest, cwd string, extraDisable []string) (string, error) {
	devInstr := BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt)
	mcpServers := map[string]any{
		"omnimail": map[string]any{
			"url":                         req.McpEndpointURL,
			"bearer_token_env_var":        bearerEnvVarName,
			"default_tools_approval_mode": "auto",
		},
	}
	for _, name := range extraDisable {
		mcpServers[name] = map[string]any{"enabled": false}
	}
	threadCfg := map[string]any{"mcp_servers": mcpServers}
	model := strings.TrimSpace(req.Model)
	threadID := strings.TrimSpace(req.RemoteSessionID)
	if threadID != "" {
		var resumed struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		resumeParams := map[string]any{
			"threadId": threadID, "sandbox": "read-only", "approvalPolicy": "never",
			"developerInstructions": devInstr, "config": threadCfg,
		}
		if model != "" {
			resumeParams["model"] = model
		}
		if err := rpc.call("thread/resume", resumeParams, false, &resumed, nil); err == nil && resumed.Thread.ID != "" {
			return resumed.Thread.ID, nil
		}
	}
	var started struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
	}
	startParams := map[string]any{
		"sandbox": "read-only", "approvalPolicy": "never", "cwd": cwd,
		"developerInstructions": devInstr, "config": threadCfg,
	}
	if model != "" {
		startParams["model"] = model
	}
	if err := rpc.call("thread/start", startParams, false, &started, nil); err != nil || started.Thread.ID == "" {
		return "", ErrProtocolFailed
	}
	return started.Thread.ID, nil
}

func codexReadModels(rpc *stdioRPC) (string, []EngineModelOptionDTO) {
	seen := make(map[string]bool)
	var out []EngineModelOptionDTO
	var defModel, cursor string
	for range 4 {
		params := map[string]any{"limit": 200}
		if cursor != "" {
			params["cursor"] = cursor
		}
		var page struct {
			Data []struct {
				ID          string `json:"id"`
				Model       string `json:"model"`
				DisplayName string `json:"displayName"`
				Hidden      bool   `json:"hidden"`
				IsDefault   bool   `json:"isDefault"`
			} `json:"data"`
			NextCursor string `json:"nextCursor"`
		}
		if rpc.call("model/list", params, false, &page, nil) != nil {
			break
		}
		for _, m := range page.Data {
			id := strings.TrimSpace(m.Model)
			if id == "" {
				id = strings.TrimSpace(m.ID)
			}
			if m.Hidden || id == "" || seen[id] {
				continue
			}
			seen[id] = true
			lbl := strings.TrimSpace(m.DisplayName)
			if lbl == "" {
				lbl = id
			}
			if m.IsDefault && defModel == "" {
				defModel = id
			}
			out = append(out, EngineModelOptionDTO{ID: id, Label: lbl, IsDefault: m.IsDefault})
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if defModel == "" && len(out) > 0 {
		defModel = out[0].ID
	}
	return defModel, out
}

func formatTomlMcpKey(name string) string {
	for _, r := range name {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
			return strconv.Quote(name)
		}
	}
	return name
}

// discoverExternalCodexMcpServers 读取本机或隔离 HOME 下 config.toml 中定义的其他 MCP 名称，
// 以便在启动侧栏会话时按名称显式设为 enabled=false，避免外部失效 OAuth 阻塞或无关工具串扰。
func discoverExternalCodexMcpServers(isoHome string) []string {
	codexHome := strings.TrimSpace(isoHome)
	if codexHome == "" {
		codexHome = strings.TrimSpace(os.Getenv("CODEX_HOME"))
	}
	if codexHome == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			codexHome = filepath.Join(home, ".codex")
		}
	}
	if codexHome == "" {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(codexHome, "config.toml"))
	if err != nil || len(raw) > 256<<10 {
		return nil
	}
	seen := map[string]bool{"omnimail": true}
	var names []string
	for _, line := range strings.Split(string(raw), "\n") {
		s := strings.TrimSpace(line)
		if !strings.HasPrefix(s, "[mcp_servers.") {
			continue
		}
		end := strings.IndexByte(s, ']')
		if end <= len("[mcp_servers.") {
			continue
		}
		rest := strings.TrimSpace(s[len("[mcp_servers."):end])
		var name string
		if strings.HasPrefix(rest, "\"") || strings.HasPrefix(rest, "'") {
			q := rest[0]
			if qEnd := strings.IndexByte(rest[1:], q); qEnd > 0 {
				name = rest[1 : qEnd+1]
			}
		} else if dot := strings.IndexByte(rest, '.'); dot > 0 {
			name = rest[:dot]
		} else {
			name = rest
		}
		name = strings.TrimSpace(name)
		if name == "" || len(name) > 64 || strings.ContainsAny(name, " \t\r\n=") || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	return names
}
