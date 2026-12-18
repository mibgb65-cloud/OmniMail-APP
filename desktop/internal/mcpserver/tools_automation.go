package mcpserver

import (
	"encoding/json"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/automation"
	"omnimail/internal/events"
)

func automationSchema() mcpToolSchema {
	return mcpToolSchema{
		Name:        "propose_automation",
		Description: "按用户要求在 OmniMail 中提交本机 Codex 自动化，支持计划任务和按发件人收信触发。提交后必须由用户在设置 → 自动化中查看并启用。不会更改原来的 ChatGPT 任务。",
		InputSchema: objSchema(map[string]any{
			"name":      strProp("用户可见的任务名，最多 80 字"),
			"prompt":    strProp("每次触发时交给 Codex 的指令，最多 12000 字"),
			"cadence":   map[string]any{"type": "string", "enum": []string{"once", "daily", "weekdays", "weekly", "mail"}},
			"localTime": strProp("定时任务必填，本机时间 HH:mm"),
			"localDate": strProp("once 必填，YYYY-MM-DD"),
			"weekday":   map[string]any{"type": "integer", "minimum": 0, "maximum": 6, "description": "weekly 必填，0 是星期日，1 是星期一"},
			"sender":    strProp("mail 必填，单个完整发件邮箱地址"),
			"subject":   strProp("mail 可选，主题包含的关键词"),
			"accountId": strProp("mail 可选，授权收件账户 ID"),
		}, "name", "prompt", "cadence"),
		Annotations: localActionToolAnnotations(true),
	}
}

func (m *Manager) toolProposeAutomation(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var task automation.Task
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &task) != nil || json.Unmarshal(raw, &fields) != nil || (task.Cadence == "weekly" && (fields["weekday"] == nil || string(fields["weekday"]) == "null")) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供完整的任务触发条件")
	}
	if task.Cadence == "mail" {
		client := gctx.Client
		if task.AccountID == "" && !client.AllAccounts && len(client.AllowedAccountIDs) == 1 {
			task.AccountID = client.AllowedAccountIDs[0]
		}
		if (task.AccountID == "" && !client.AllAccounts) || (task.AccountID != "" && !clientAllowsAccount(client, task.AccountID)) {
			return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "请选择一个已授权的收件账户")
		}
	}
	saved, err := automation.Propose(gctx.context(), gctx.Session.DB, task, time.Now(), gctx.Client.ID, gctx.Client.Name)
	if err != nil {
		return toolOutcome{}, err
	}
	status := "pending_review"
	if saved.ID == "" {
		status = "already_submitted"
	} else if m.bus != nil {
		m.bus.Emit(events.AgentAutomation, map[string]string{"profileId": gctx.Session.Meta.ID, "status": "proposed"})
	}
	return toolOutcome{Summary: "提交自动化供用户确认", Data: map[string]string{"status": status, "review": "OmniMail → 设置 → 自动化"}}, nil
}
