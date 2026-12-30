package agentharness

import (
	"context"
	"encoding/json"
	"strings"
)

type PermissionPolicy struct {
	ProfileDir          string
	WorkDir             string
	AdvancedPermissions bool
}

func EvaluateToolCallPermission(rawTool string, rawInput json.RawMessage, profileDir, workDir string) EvalOutcome {
	return EvaluateToolCallPermissionWithPolicy(rawTool, rawInput, PermissionPolicy{ProfileDir: profileDir, WorkDir: workDir})
}

func EvaluateToolCallPermissionWithPolicy(rawTool string, rawInput json.RawMessage, policy PermissionPolicy) EvalOutcome {
	tool, innerInput := unwrapDeferredToolCall(rawTool, rawInput)
	inputText := compactJSONPreview(innerInput, 220)
	if isForbiddenOmniMailSecretTarget(string(innerInput), policy.ProfileDir) {
		return EvalOutcome{
			Decision:      "hard_deny",
			EffectiveTool: tool,
			Summary:       "已阻止直接访问 OmniMail 的敏感凭据或本地数据",
			Detail:        inputText,
			RiskLevel:     "elevated",
		}
	}
	if isPreAuthorizedSafeTool(tool, innerInput, policy.WorkDir) {
		return EvalOutcome{
			Decision:      "auto_allow",
			EffectiveTool: tool,
			Summary:       "已自动允许安全工具",
			RiskLevel:     "normal",
		}
	}
	if outcome, ok := commandPermission(tool, innerInput, policy.AdvancedPermissions); ok {
		return outcome
	}
	risk := "normal"
	lower := strings.ToLower(tool)
	if strings.Contains(lower, "bash") || strings.Contains(lower, "shell") ||
		strings.Contains(lower, "command") || strings.Contains(lower, "exec") ||
		strings.Contains(lower, "write") || strings.Contains(lower, "edit") ||
		strings.Contains(lower, "delete") {
		risk = "elevated"
	}
	return EvalOutcome{
		Decision:      "ask_user",
		EffectiveTool: tool,
		Summary:       summarizePermissionPrompt(tool, innerInput),
		Detail:        inputText,
		RiskLevel:     risk,
	}
}

func ResolveSinkPermission(ctx context.Context, sink EventSink, rawTool string, rawInput json.RawMessage, profileDir, workDir string) (bool, string, string) {
	return ResolveSinkPermissionWithPolicy(ctx, sink, rawTool, rawInput, PermissionPolicy{ProfileDir: profileDir, WorkDir: workDir})
}

func ResolveSinkPermissionWithPolicy(ctx context.Context, sink EventSink, rawTool string, rawInput json.RawMessage, policy PermissionPolicy) (bool, string, string) {
	ev := EvaluateToolCallPermissionWithPolicy(rawTool, rawInput, policy)
	switch ev.Decision {
	case "auto_allow":
		return true, ev.EffectiveTool, ""
	case "hard_deny":
		return false, ev.EffectiveTool, ev.Summary
	default:
		prompter, ok := sink.(PermissionPrompter)
		if !ok || prompter == nil {
			return false, ev.EffectiveTool, "当前无法弹出授权确认，已拒绝运行 " + ev.EffectiveTool
		}
		dec := prompter.RequestToolPermission(ctx, ToolPermissionRequest{
			ToolName: ev.EffectiveTool, Summary: ev.Summary, Detail: ev.Detail,
			RiskLevel: ev.RiskLevel, PerCommand: ev.PerCommand,
		})
		if dec == PermissionAllowOnce || dec == PermissionAllowSession {
			return true, ev.EffectiveTool, ""
		}
		return false, ev.EffectiveTool, "你已在 OmniMail 中拒绝运行 " + ev.EffectiveTool
	}
}
