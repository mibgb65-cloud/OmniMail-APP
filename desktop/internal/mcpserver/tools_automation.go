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
		Description: "提交本机定时或来信自动化任务提案（提交后须由用户在“设置 → 自动化”确认启用，后台自动化不可调用）。条件必填：cadence=once 须填 localDate+localTime；daily/weekdays 须填 localTime；weekly 须填 weekday+localTime；mail 须填 sender（限定邮箱密钥还须传授权 accountId）。",
		InputSchema: objSchema(map[string]any{
			"name":      map[string]any{"type": "string", "minLength": 1, "maxLength": 80, "description": "必填，用户可见的任务名称（最多 80 字符）"},
			"prompt":    map[string]any{"type": "string", "minLength": 1, "maxLength": 12000, "description": "必填，每次触发时交给智能体的清晰指令（最多 12000 字符）"},
			"cadence":   enumProp([]string{"once", "daily", "weekdays", "weekly", "mail"}, "必填，触发方式：once(单次)/daily(每天)/weekdays(工作日)/weekly(每周)/mail(来信触发)"),
			"localTime": strProp("once/daily/weekdays/weekly 必填，本机时间 HH:mm（如 09:00）"),
			"localDate": strProp("仅 cadence=once 必填，日期 YYYY-MM-DD（如 2026-12-25）"),
			"weekday":   intRangeProp(0, 6, "仅 cadence=weekly 必填，0=星期日，1=星期一，…，6=星期六"),
			"sender":    strProp("仅 cadence=mail 必填，单个完整发件人邮箱地址"),
			"subject":   strProp("仅 cadence=mail 可选，邮件主题须包含的关键词"),
			"accountId": strProp("仅 cadence=mail 可选，授权收件邮箱 ID（由 list_accounts 返回）"),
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
