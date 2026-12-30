package omniagent

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/cloudwego/eino/schema"

	"omnimail/internal/ai"
)

// 工具名称和参数声明只从已注册目录取，模型提供的任意名称和参数值不进入错误记录。
func (r *Run) callInfo(name string) *schema.ToolInfo {
	if d, ok := r.workspaceTools[name]; ok {
		return d.info
	}
	for _, def := range definitions {
		if def.Name == name && r.available(name) {
			return def.ToolInfo
		}
	}
	return nil
}

func (r *Run) callFeedback(c ai.AgentCall) string {
	info := r.callInfo(c.RejectedTool)
	if info == nil {
		return c.Rejection
	}
	feedback := map[string]any{"error": "invalid_arguments", "tool": info.Name, "message": c.Rejection, "retry": "按此工具的声明修正参数后重试。只使用已返回的邮箱 ID、资料编号和游标。"}
	if params, err := info.ToJSONSchema(); err == nil {
		raw, err := json.Marshal(params)
		if err == nil && len(raw) <= 6000 {
			feedback["parameters"] = json.RawMessage(raw)
		}
	}
	if info.Name == "search_messages" && r.workspaceTools != nil {
		feedback["hint"] = "邮箱浏览、发件人筛选、批量检索或排序请使用 search_mailbox。可省略 query，批量词传 keywords，发件人用 sender，主题清单用 view=subjects。order=asc 最早优先，desc 最新优先。"
	}
	if info.Name == "read_selected_mail" && r.workspaceTools != nil {
		feedback["hint"] = "read_selected_mail 只接受本次所选资料的 M 编号，不能读取检索结果 S 编号或真实邮件 ID；这些邮件请改用 get_message 的 mailId（支持本次资料编号 S1、M1 或真实邮件 ID）。不要重复提交同一错误调用。"
	}
	raw, _ := json.Marshal(feedback)
	return string(raw)
}

func invalidCalls(calls []ai.AgentCall) bool {
	return len(calls) > 0 && !slices.ContainsFunc(calls, func(c ai.AgentCall) bool { return c.Name != "invalid_call" })
}

func stalledCalls(result ai.AgentResponse) string {
	if invalidCalls(result.Calls) {
		var reasons []string
		for _, c := range result.Calls {
			if !slices.Contains(reasons, c.Rejection) {
				reasons = append(reasons, c.Rejection)
			}
		}
		return "连续工具请求未能通过校验，已停止自动尝试。" + strings.Join(reasons, " ")
	}
	return "相同操作反复执行，任务已停止。请查看已完成的步骤。"
}
