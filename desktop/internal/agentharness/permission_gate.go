package agentharness

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// EvalOutcome 描述工具权限静态预检结果：
// Decision == "auto_allow" 直接放行；"hard_deny" 触碰安全红线硬拦截；"ask_user" 交由前端内联审批卡片确认。
type EvalOutcome struct {
	Decision      string // "auto_allow" | "hard_deny" | "ask_user"
	EffectiveTool string
	Summary       string
	Detail        string
	RiskLevel     string // "normal" | "elevated"
	PerCommand    bool
}

func unwrapDeferredToolCall(rawTool string, rawInput json.RawMessage) (string, json.RawMessage) {
	name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rawTool), "Run "))
	if strings.EqualFold(name, "DeferExecuteTool") && len(rawInput) > 0 {
		var wrapper struct {
			ToolName  string          `json:"toolName"`
			Params    json.RawMessage `json:"params"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if json.Unmarshal(rawInput, &wrapper) == nil && strings.TrimSpace(wrapper.ToolName) != "" {
			inner := wrapper.Params
			if len(inner) == 0 {
				inner = wrapper.Arguments
			}
			return normalizeOmnimailToolAlias(wrapper.ToolName), inner
		}
	}
	return normalizeOmnimailToolAlias(name), rawInput
}

func normalizeOmnimailToolAlias(name string) string {
	t := strings.TrimSpace(name)
	for _, pfx := range []string{"mcp__omnimail__", "mcp_omnimail_", "omnimail."} {
		if strings.HasPrefix(t, pfx) {
			return "mcp__omnimail__" + strings.TrimPrefix(t, pfx)
		}
	}
	return t
}

func isPreAuthorizedSafeTool(tool string, rawInput json.RawMessage, workDir string) bool {
	if strings.HasPrefix(tool, "mcp__omnimail__") {
		return true
	}
	switch tool {
	case "ToolSearch", "ListMcpResources", "ReadMcpResource", "WaitForMcpServers":
		return true
	case "Read", "Glob", "Grep":
		return isInputWithinWorkDir(rawInput, workDir)
	}
	return false
}

func isInputWithinWorkDir(rawInput json.RawMessage, workDir string) bool {
	if strings.TrimSpace(workDir) == "" || len(rawInput) == 0 {
		return true
	}
	var fields map[string]any
	if json.Unmarshal(rawInput, &fields) != nil {
		return true
	}
	cleanRoot := filepath.Clean(workDir)
	for _, key := range []string{"file_path", "path", "filePath", "directory"} {
		v, _ := fields[key].(string)
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		target := v
		if !filepath.IsAbs(target) {
			target = filepath.Join(cleanRoot, target)
		}
		rel, err := filepath.Rel(cleanRoot, filepath.Clean(target))
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return false
		}
	}
	return true
}

func isForbiddenOmniMailSecretTarget(rawText, profileDir string) bool {
	lower := strings.ToLower(rawText)
	for _, kw := range []string{"secrets.vault", "omnimail.db", "agent-mcp-tmp", "omnimail_ephemeral_mcp_token"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	if p := strings.TrimSpace(profileDir); p != "" {
		normProf := strings.ToLower(filepath.ToSlash(filepath.Clean(p)))
		normText := strings.ToLower(strings.ReplaceAll(rawText, `\\`, `/`))
		normText = strings.ReplaceAll(normText, `\`, `/`)
		if strings.Contains(normText, normProf+"/blobs") || strings.Contains(normText, normProf+"/omnimail") {
			return true
		}
	}
	return false
}

func summarizePermissionPrompt(tool string, rawInput json.RawMessage) string {
	var m map[string]any
	_ = json.Unmarshal(rawInput, &m)
	for _, k := range []string{"url", "command", "cmd", "file_path", "path", "filePath", "query"} {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			s = strings.TrimSpace(s)
			if len([]rune(s)) > 72 {
				s = string([]rune(s)[:72]) + "…"
			}
			return tool + " · " + s
		}
	}
	return "请求运行工具 " + tool
}

func compactJSONPreview(raw json.RawMessage, maxRunes int) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "{}" || s == "null" {
		return ""
	}
	runes := []rune(s)
	if len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "…"
	}
	return s
}
