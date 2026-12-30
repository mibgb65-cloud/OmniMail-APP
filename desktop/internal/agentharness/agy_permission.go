package agentharness

import (
	"context"
	"encoding/json"
	"strings"
)

func resolveAgyPermissionOption(ctx context.Context, sink EventSink, params json.RawMessage, profileDir, workDir string, advancedPermissions bool) (string, bool, string, string) {
	var req struct {
		ToolCall struct {
			Title    string          `json:"title"`
			Name     string          `json:"name"`
			RawInput json.RawMessage `json:"rawInput"`
			Meta     map[string]any  `json:"_meta"`
		} `json:"toolCall"`
		ToolName string `json:"toolName"`
		Options  []struct {
			OptionID string `json:"optionId"`
			Kind     string `json:"kind"`
		} `json:"options"`
	}
	if json.Unmarshal(params, &req) != nil {
		return "reject", false, "permission_guard", "权限请求内容无效"
	}
	rawTool := firstNonEmpty(req.ToolName, req.ToolCall.Name)
	if rawTool == "" {
		if mName, ok := req.ToolCall.Meta["codebuddy.ai/toolName"].(string); ok {
			rawTool = mName
		}
	}
	if rawTool == "" {
		rawTool = firstNonEmpty(req.ToolCall.Title, "external_tool")
	}
	targetLower := strings.ToLower(strings.TrimSpace(rawTool + " " + req.ToolCall.Title))
	if strings.Contains(targetLower, "omnimail") && !isForbiddenOmniMailSecretTarget(string(req.ToolCall.RawInput), profileDir) {
		return pickAgyOptionID(req.Options, true), true, rawTool, ""
	}
	policy := PermissionPolicy{
		ProfileDir: profileDir, WorkDir: workDir,
		AdvancedPermissions: advancedPermissions,
	}
	allowed, effTool, denyMsg := ResolveSinkPermissionWithPolicy(ctx, sink, rawTool, req.ToolCall.RawInput, policy)
	return pickAgyOptionID(req.Options, allowed), allowed, effTool, denyMsg
}

func pickAgyOptionID(opts []struct {
	OptionID string `json:"optionId"`
	Kind     string `json:"kind"`
}, allow bool) string {
	want := "reject"
	if allow {
		want = "allow"
	}
	fallback := ""
	// 优先一次性选项，避免 CLI 缓存的常驻许可绕过逐条确认。
	for _, opt := range opts {
		k, id := strings.ToLower(opt.Kind), strings.ToLower(opt.OptionID)
		match := strings.Contains(k, want) || strings.Contains(id, want)
		if !allow {
			match = match || strings.Contains(k, "deny") || strings.Contains(id, "deny")
		}
		if match && (strings.Contains(k, "once") || strings.Contains(id, "once")) {
			return opt.OptionID
		}
		if fallback == "" && match {
			fallback = opt.OptionID
		}
	}
	if fallback != "" {
		return fallback
	}
	return want
}
