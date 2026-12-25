package omniagent

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"fmt"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/automation"
)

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
	if a.Section == "task" {
		var name string
		if err := rt.Session.DB.QueryRowContext(ctx, `SELECT name FROM agent_automations WHERE id=? AND proposed_by=''`, a.TaskID).Scan(&name); err != nil {
			return "", ErrScope
		}
		return "读取自动化“" + name + "”的执行要求、条件和操作，脱敏后发给模型以准备修改。", nil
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
	return i.args.inquiry().Read(ctx, i.Session.DB)
}

// 只认可本轮成功读取的任务详情。列表、其他任务和用户跳过的调用均不包含这份授权。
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
			if json.Unmarshal(call.Args, &query) == nil && query.Section == "task" && query.TaskID == id && query.Offset == 0 {
				return true
			}
		}
	}
	return false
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
	id := fmt.Sprintf("P%d", len(r.Progress.Proposals)+1)
	if r.Plans == nil {
		r.Plans = map[string]automation.Task{}
	}
	r.Plans[id] = t
	p := agentharness.OmniProposal{ID: id, Kind: i.name, Title: t.Name, Body: t.Prompt, Event: t.Workflow.Event, Editing: t.Edit != nil}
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
	return "已生成自动化配置预览。请用户点击查看并确认，在设置中核对配置后应用。", nil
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
