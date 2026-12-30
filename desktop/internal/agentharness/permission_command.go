package agentharness

import (
	"encoding/json"
	"strings"
)

func commandPermission(tool string, rawInput json.RawMessage, advanced bool) (EvalOutcome, bool) {
	if !isCommandTool(tool, rawInput) {
		return EvalOutcome{}, false
	}
	detail := commandPermissionDetail(rawInput)
	if !advanced {
		return EvalOutcome{
			Decision: "hard_deny", EffectiveTool: tool,
			Summary: "未开启命令行与高级权限，已阻止执行本机命令",
			Detail:  detail, RiskLevel: "elevated", PerCommand: true,
		}, true
	}
	summary := "执行本机命令"
	if command := commandText(rawInput); command != "" {
		summary += " · " + clipText(command, 72)
	}
	return EvalOutcome{
		Decision: "ask_user", EffectiveTool: tool,
		Summary: summary, Detail: detail, RiskLevel: "elevated", PerCommand: true,
	}, true
}

func isCommandTool(tool string, rawInput json.RawMessage) bool {
	lower := strings.ToLower(strings.TrimSpace(tool))
	for _, key := range []string{"bash", "powershell", "shell", "command", "exec", "terminal"} {
		if strings.Contains(lower, key) {
			return true
		}
	}
	var fields map[string]any
	if json.Unmarshal(rawInput, &fields) == nil {
		for _, key := range []string{"command", "cmd", "commandActions"} {
			if _, ok := fields[key]; ok {
				return true
			}
		}
	}
	return false
}

func commandPermissionDetail(rawInput json.RawMessage) string {
	command := commandText(rawInput)
	var fields map[string]any
	_ = json.Unmarshal(rawInput, &fields)
	cwd := firstStringField(fields, "cwd", "workdir", "workDir", "directory")
	reason := firstStringField(fields, "reason", "description")
	var parts []string
	if command != "" {
		parts = append(parts, "命令："+clipText(command, 3000))
	}
	if cwd != "" {
		parts = append(parts, "工作目录："+clipText(cwd, 1024))
	}
	if reason != "" {
		parts = append(parts, "说明："+clipText(reason, 500))
	}
	if len(parts) == 0 {
		if preview := compactJSONPreview(rawInput, 1000); preview != "" {
			parts = append(parts, "参数："+preview)
		}
	}
	if len(parts) == 0 {
		return "将请求执行本机命令。"
	}
	return strings.Join(parts, "\n") + "\n命令以当前用户权限运行，可能读取或修改本机文件。"
}

func commandText(rawInput json.RawMessage) string {
	var fields map[string]any
	if json.Unmarshal(rawInput, &fields) != nil {
		return ""
	}
	for _, key := range []string{"command", "cmd", "script"} {
		if text := valueText(fields[key]); text != "" {
			return text
		}
	}
	return ""
}

func firstStringField(fields map[string]any, keys ...string) string {
	for _, key := range keys {
		if text := valueText(fields[key]); text != "" {
			return text
		}
	}
	return ""
}

func valueText(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case []any:
		var parts []string
		for _, item := range v {
			if text, ok := item.(string); ok && strings.TrimSpace(text) != "" {
				parts = append(parts, strings.TrimSpace(text))
			}
		}
		return strings.Join(parts, " ")
	default:
		return ""
	}
}

func clipText(text string, maxRunes int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= maxRunes {
		return string(runes)
	}
	return string(runes[:maxRunes]) + "…"
}
