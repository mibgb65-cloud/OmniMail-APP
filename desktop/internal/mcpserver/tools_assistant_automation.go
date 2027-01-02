package mcpserver

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/automation"
	"omnimail/internal/events"
)

// 这两项工具仅随交互式内置会话发放，外部插件的提案权限沿用原范围。
func automationEditorSchemas() []mcpToolSchema {
	return []mcpToolSchema{
		{Name: "read_automations", Description: automation.ReadHelp, Annotations: readOnlyToolAnnotations(), InputSchema: objSchema(map[string]any{
			"section": enumProp([]string{"schema", "tasks", "task", "models", "capabilities", "preview", "runs", "accounts", "rules", "labels", "folders", "contacts", "groups", "clients"}, "查看事件语法、任务列表、任务详情或关联目录"), "taskId": strProp("section=task/preview/runs 时必填"), "query": strProp("可选名称关键词"), "offset": intRangeProp(0, 10000000, "可选，上一页的 nextOffset"),
		}, "section")},
		{Name: "configure_automation", Description: automation.ChangeHelp, Annotations: localActionToolAnnotations(true), InputSchema: objSchema(map[string]any{
			"changes": strProp("JSON 对象字符串，可设置 name、workflow、engine、options、prompt 和定时计划，或单独提交 operation 及需要的 runId"), "taskId": strProp("编辑现有任务时必填"), "revision": intRangeProp(1, 2147483647, "编辑时填写任务当前版本"),
		}, "changes")},
	}
}

func (m *Manager) toolReadAutomations(g *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var q automation.Inquiry
	if len(raw) > 4096 || jsonv2.Unmarshal(raw, &q, jsonv2.RejectUnknownMembers(true)) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请核对查询类别与任务编号")
	}
	data, err := q.Inspect(g.context(), g.Session, m.AutomationCatalog)
	return toolOutcome{Data: map[string]string{"result": data}, Summary: "查看自动化配置"}, err
}

func (m *Manager) toolConfigureAutomation(g *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var c automation.Change
	if len(raw) > 262144 || jsonv2.Unmarshal(raw, &c, jsonv2.RejectUnknownMembers(true)) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请核对自动化修改项")
	}
	now := time.Now()
	engine := g.InternalLease.EngineName
	if engine == "" {
		engine = "codex"
	}
	t, err := automation.PrepareChange(g.context(), g.Session.DB, c, engine, now)
	if err != nil {
		return toolOutcome{}, err
	}
	t.OriginTurn = g.InternalLease.AgentTurnID
	source := t.OriginTurn
	if source == "" {
		source = g.Client.ID
	}
	saved, err := automation.ProposeChange(g.context(), g.Session.DB, t, now, engine+":"+source, g.Client.Name, nil)
	if err != nil {
		return toolOutcome{}, err
	}
	status := "pending_review"
	if saved.ID == "" {
		status = "already_submitted"
	} else if m.bus != nil {
		m.bus.Emit(events.AgentAutomation, map[string]string{"profileId": g.Session.Meta.ID, "status": "proposed", "proposalId": saved.ID})
	}
	return toolOutcome{Data: map[string]string{"status": status, "review": "请用户在 OmniMail 对话中确认", "proposalId": saved.ID}, Summary: "提交自动化配置供确认"}, nil
}
