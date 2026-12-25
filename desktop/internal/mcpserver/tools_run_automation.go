package mcpserver

import (
	"bytes"
	"encoding/json"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/automation"
	"omnimail/internal/events"
)

func runAutomationSchema() mcpToolSchema {
	return mcpToolSchema{
		Name:        "run_automation",
		Description: "请求本机执行已向本客户端开放的指定自动化任务（仅外部授权密钥可用）。taskId 与 revision 必须来自“设置 → 自动化”或 read_business_data(resource=\"automations\")，mailIds 须为授权邮箱内的真实邮件 ID。",
		InputSchema: objSchema(map[string]any{
			"taskId":   map[string]any{"type": "string", "minLength": 1, "maxLength": 128, "description": "必填，已启用且绑定本客户端的自动化任务 ID"},
			"revision": intRangeProp(1, 1000000000, "必填，任务当前版本号（正整数，与设置页或 automations 资源的 revision 一致）"),
			"mailIds":  strArrBoundsProp(1, 64, "必填，1 至 64 封授权邮箱内的真实邮件 ID（由 search_messages 返回）"),
		}, "taskId", "revision", "mailIds"),
		Annotations: mcpToolAnnotations{DestructiveHint: true, OpenWorldHint: true},
	}
}

func (m *Manager) toolRunAutomation(g *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var args struct {
		TaskID   string   `json:"taskId"`
		Revision int      `json:"revision"`
		MailIDs  []string `json:"mailIds"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if g.InternalLease != nil || g.Client.internalAgent || g.Client.automated || g.Client.ID == "" || len(raw) > 65536 || !json.Valid(raw) || decoder.Decode(&args) != nil || len(args.MailIDs) == 0 || len(args.MailIDs) > 64 || len(args.TaskID) == 0 || len(args.TaskID) > 128 || args.Revision < 1 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "仅支持已授权的任务编号、版本及 1 至 64 封邮件")
	}
	_, err := automation.RunSelection(g.context(), g.Session.DB, args.TaskID, args.Revision, args.MailIDs, g.Client.ID, time.Now())
	if err != nil {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "请核对任务、版本、邮件条件和授权范围")
	}
	if m.bus != nil {
		m.bus.Emit(events.AgentAutomation, map[string]string{"profileId": g.Session.Meta.ID, "status": "queued"})
	}
	return toolOutcome{Summary: "请求运行已授权的自动化", Data: map[string]string{"status": "queued"}}, nil
}
