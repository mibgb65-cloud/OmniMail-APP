package omniagent

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"fmt"
	"slices"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/automation"
)

// 模型探测和运行状态属于本轮快照，等待用户期间不重复发起探测或重放变化中的目录。
func dynamicInquiry(raw []byte) bool {
	var q automation.Inquiry
	if json.Unmarshal(raw, &q) != nil {
		return false
	}
	switch q.Section {
	case "capabilities", "models", "runs", "preview":
		return true
	}
	return false
}

func (a arguments) inquiry() automation.Inquiry {
	return automation.Inquiry{Section: a.Section, TaskID: a.TaskID, Query: a.Query, Offset: a.Offset}
}
func (a arguments) change() automation.Change {
	return automation.Change{TaskID: a.TaskID, Revision: a.Revision, Changes: a.Changes}
}

func (rt Runtime) automationReadPermission(ctx context.Context, a arguments) (string, error) {
	if a.Section == "schema" {
		return "", nil
	}
	if a.Section == "models" || a.Section == "capabilities" {
		return "查询当前工作空间的执行引擎、模型与授权能力。", nil
	}
	if a.Section == "task" || a.Section == "preview" || a.Section == "runs" {
		var name string
		if err := rt.Session.DB.QueryRowContext(ctx, `SELECT name FROM agent_automations WHERE id=? AND proposed_by=''`, a.TaskID).Scan(&name); err != nil {
			return "", ErrScope
		}
		scope := map[string]string{"task": "任务配置和版本", "preview": "匹配预览", "runs": "执行记录和操作回执"}
		return "读取自动化“" + name + "”的" + scope[a.Section] + "，提供给模型。", nil
	}
	label := map[string]string{"tasks": "自动化任务", "accounts": "邮箱", "rules": "收件规则", "folders": "文件夹", "labels": "标签", "groups": "联系人分组", "contacts": "联系人", "clients": "可运行自动化的客户端"}[a.Section]
	if label == "" {
		return "", ErrScope
	}
	if a.Query != "" {
		label += "中与“" + a.Query + "”匹配的项目"
	}
	return "查询当前工作空间的" + label + "，将本页名称、编号及关联信息脱敏后发给模型。", nil
}

func (i invocation) readAutomations(ctx context.Context) (string, error) {
	return i.args.inquiry().Inspect(ctx, i.Session, i.Catalog)
}

// 只根据尚未失效的成功读取提示下一步，不把来自任务或邮件的文本拼入系统指令。
func (r *Run) automationProgress() string {
	if !r.readAutomation("") {
		return ""
	}
	return "\n本轮已成功读取自动化任务详情和版本。若目标一致，直接按本次用户要求调用 configure_automation 或回答查询，无需再次读取。只改时间时 changes 示例为 {\"localTime\":\"09:30\"}，归档为 {\"operation\":\"archive\"}，两者均为 JSON 字符串。"
}

// 只认可本轮成功读取的任务详情。列表、其他任务和用户跳过的调用均不包含这份授权。
// 空编号只用于判断能否提示进度，提交修改时须匹配具体任务。
func (r *Run) readAutomation(id string) bool {
	index := 0
	for _, round := range r.Rounds {
		for _, call := range round.Calls {
			_, allowed := r.Reads[index]
			index++
			if !allowed || call.Name != "read_automations" {
				continue
			}
			var query automation.Inquiry
			if json.Unmarshal(call.Args, &query) == nil && query.Section == "task" && query.Offset == 0 && (id == "" || query.TaskID == id) {
				return true
			}
		}
	}
	return false
}

const existingPreview = "该配置已生成确认卡片，请直接提醒用户核对。"

// 仅在整批调用都复用了当前回合的预览时结束，避免继续向模型请求相同操作。
func (r *Run) reusedAutomationPreviews() bool {
	if len(r.Plans) == 0 || len(r.Rounds) == 0 {
		return false
	}
	calls := r.Rounds[len(r.Rounds)-1].Calls
	return len(calls) > 0 && !slices.ContainsFunc(calls, func(c ai.AgentCall) bool {
		return (c.Name != "configure_automation" && c.Name != "automation_preview") || c.Result != existingPreview
	})
}

func (i invocation) configureAutomation(ctx context.Context) (string, error) {
	r := i.run
	if i.args.TaskID != "" && !r.readAutomation(i.args.TaskID) {
		return "修改前请先用 read_automations 读取该任务的详情和版本。用户跳过读取时请停止修改。", ErrScope
	}
	t, err := automation.PrepareChange(ctx, i.Session.DB, i.args.change(), "omni", time.Now())
	if err != nil {
		if apperr.CodeOf(err) == apperr.CodeInvalidInput {
			return err.Error(), err
		}
		return "", err
	}
	return r.addAutomationPreview(t)
}

func (r *Run) addAutomationPreview(t automation.Task) (string, error) {
	id := fmt.Sprintf("P%d", len(r.Progress.Proposals)+1)
	if r.Plans == nil {
		r.Plans = map[string]automation.Task{}
	}
	t.OriginTurn = r.ID
	key := digest(t)
	for _, plan := range r.Plans {
		if digest(plan) == key {
			return existingPreview, nil
		}
	}
	r.Plans[id] = t
	p := agentharness.OmniProposal{ID: id, Kind: "configure_automation", Operation: t.Operation, Title: t.Name, Body: t.Prompt, Event: t.Workflow.Event, Editing: t.Edit != nil}
	if p.Event == "schedule" {
		p.Start = t.LocalTime
		p.End = t.LocalDate
		p.Cadence = t.Cadence
		p.Weekday = t.Weekday
		p.MonthDay = t.Workflow.MonthDay
		p.Interval = t.Workflow.Interval
	}
	for _, op := range t.Workflow.Actions {
		p.Operations = append(p.Operations, op.Type)
	}
	r.Progress.Proposals = append(r.Progress.Proposals, p)
	return "已生成自动化确认卡片。相同配置只提交一次，请用户核对并确认。", nil
}

func (rt Runtime) submitAutomation(ctx context.Context, r *Run, p agentharness.OmniProposal) (agentharness.OmniProposal, error) {
	t, ok := r.Plans[p.ID]
	if !ok || t.Workflow == nil || !r.available("configure_automation") {
		return p, ErrStale
	}
	_, err := automation.ProposeChange(ctx, rt.Session.DB, t, time.Now(), ActionID(r.ID, p.ID), "Omni AI", func(tx *sql.Tx, id string) error {
		p.Saved = id
		_, err := tx.ExecContext(ctx, `INSERT INTO omni_proposals(run_id,ref,result) VALUES(?,?,?)`, r.ID, p.ID, id)
		return err
	})
	if err != nil {
		return agentharness.OmniProposal{}, err
	}
	return p, nil
}
