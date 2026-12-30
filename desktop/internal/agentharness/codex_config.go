package agentharness

import (
	"errors"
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

func codexTurnArgs(endpointURL string, advancedPermissions bool) []string {
	mcpInline := fmt.Sprintf(
		"mcp_servers={omnimail={url=%q,bearer_token_env_var=%q,default_tools_approval_mode=\"auto\"}}",
		endpointURL, bearerEnvVarName,
	)
	args := []string{
		"app-server", "--listen", "stdio://",
		"-c", `web_search="disabled"`,
		"-c", mcpInline,
	}
	if !advancedPermissions {
		args = append(args, "--disable", "shell_tool")
	}
	return append(args,
		"--disable", "apps", "--disable", "plugins",
		"--disable", "browser_use", "--disable", "computer_use", "--disable", "hooks",
	)
}

func codexEnsureThread(rpc *stdioRPC, req TurnRequest, cwd string, onStartup func(rpcEnvelope) error) (string, error) {
	devInstr := BuildSystemPrompt(req.KnowledgeDir, req.SkillID, req.SkillPrompt, req.AdvancedPermissions)
	threadCfg := map[string]any{
		"mcp_servers": map[string]any{
			"omnimail": map[string]any{
				"url":                         req.McpEndpointURL,
				"bearer_token_env_var":        bearerEnvVarName,
				"default_tools_approval_mode": "auto",
			},
		},
	}
	sandbox, approvalPolicy := codexPolicy(req)
	model := strings.TrimSpace(req.Model)
	threadID := strings.TrimSpace(req.RemoteSessionID)
	if threadID != "" {
		var resumed struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		resumeParams := map[string]any{
			"excludeTurns": true, "threadId": threadID, "sandbox": sandbox, "approvalPolicy": approvalPolicy,
			"developerInstructions": devInstr, "config": threadCfg, "cwd": cwd,
		}
		if req.AdvancedPermissions {
			resumeParams["approvalsReviewer"] = "user"
		}
		if model != "" {
			resumeParams["model"] = model
		}
		if err := rpc.call("thread/resume", resumeParams, false, &resumed, onStartup); err != nil {
			return "", errors.New("无法恢复 Codex 会话，请重试或新建会话")
		}
		if resumed.Thread.ID != threadID {
			return "", ErrProtocolFailed
		}
		return threadID, nil
	}
	var started struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
	}
	startParams := map[string]any{
		"sandbox": sandbox, "approvalPolicy": approvalPolicy, "cwd": cwd,
		"developerInstructions": devInstr, "config": threadCfg,
	}
	if req.AdvancedPermissions {
		startParams["approvalsReviewer"] = "user"
	}
	if model != "" {
		startParams["model"] = model
	}
	if err := rpc.call("thread/start", startParams, false, &started, onStartup); err != nil {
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
	visited := make(map[string]bool)
	for !visited[cursor] {
		visited[cursor] = true
		params := map[string]any{"limit": 200}
		if cursor != "" {
			params["cursor"] = cursor
		}
		var page struct {
			Data []struct {
				Supported     []struct{ ReasoningEffort string } `json:"supportedReasoningEfforts"`
				DefaultEffort string                             `json:"defaultReasoningEffort"`
				ID            string                             `json:"id"`
				Model         string                             `json:"model"`
				DisplayName   string                             `json:"displayName"`
				Hidden        bool                               `json:"hidden"`
				IsDefault     bool                               `json:"isDefault"`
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
			item := EngineModelOptionDTO{ID: id, Label: lbl, IsDefault: m.IsDefault, DefaultEffort: m.DefaultEffort}
			for _, e := range m.Supported {
				if e.ReasoningEffort != "" && ValidEffort(e.ReasoningEffort) {
					item.Efforts = append(item.Efforts, e.ReasoningEffort)
				}
			}
			out = append(out, item)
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

func codexPolicy(req TurnRequest) (sandbox, approvalPolicy string) {
	if req.AdvancedPermissions {
		return "danger-full-access", "untrusted"
	}
	return "read-only", "never"
}
