package agentharness

import (
	"fmt"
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

func codexTurnArgs(endpointURL string) []string {
	mcpInline := fmt.Sprintf(
		"mcp_servers={omnimail={url=%q,bearer_token_env_var=%q,default_tools_approval_mode=\"auto\"}}",
		endpointURL, bearerEnvVarName,
	)
	return []string{
		"app-server", "--listen", "stdio://",
		"-c", `web_search="disabled"`,
		"-c", mcpInline,
		"--disable", "shell_tool", "--disable", "apps", "--disable", "plugins",
		"--disable", "browser_use", "--disable", "computer_use", "--disable", "hooks",
	}
}

func codexEnsureThread(rpc *stdioRPC, req TurnRequest, cwd string) (string, error) {
	devInstr := BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt)
	threadCfg := map[string]any{
		"mcp_servers": map[string]any{
			"omnimail": map[string]any{
				"url":                         req.McpEndpointURL,
				"bearer_token_env_var":        bearerEnvVarName,
				"default_tools_approval_mode": "auto",
			},
		},
	}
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
	if err := rpc.call("thread/start", startParams, false, &started, nil); err != nil {
		return "", err
	}
	if started.Thread.ID == "" {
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
			id := firstNonEmpty(m.Model, m.ID)
			if m.Hidden || id == "" || seen[id] {
				continue
			}
			seen[id] = true
			lbl := firstNonEmpty(m.DisplayName, id)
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

func firstNonEmpty(a, b string) string {
	if s := strings.TrimSpace(a); s != "" {
		return s
	}
	return strings.TrimSpace(b)
}
