package automation

import (
	"context"
	"database/sql"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"strings"
	"time"

	"omnimail/internal/conditions"
)

// EditTarget 只由后台根据原任务生成。确认时以数据库中的映射为准。
type EditTarget struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
	Enabled  bool   `json:"enabled"`
}

type Change struct {
	TaskID   string `json:"taskId,omitempty"`
	Revision int    `json:"revision,omitempty"`
	Changes  string `json:"changes"`
}

func editableTask(task Task) Task {
	if task.Workflow != nil {
		return task
	}
	w := &Workflow{Event: "schedule", Mode: "AND", Actions: []Action{{Type: "agent"}}}
	if task.Cadence == "mail" {
		w.Event = "received"
		if task.AccountID != "" {
			w.Accounts = []string{task.AccountID}
		}
		w.Conditions = []conditions.Condition{{Field: "sender_email", Operator: "equals", Value: task.Sender}}
		if task.Subject != "" {
			w.Conditions = append(w.Conditions, conditions.Condition{Field: "subject", Operator: "contains", Value: task.Subject})
		}
		task.Cadence, task.AccountID, task.Sender, task.Subject = "event", "", "", ""
	}
	task.Workflow = w
	return task
}

func (c Change) Validate() error {
	if !valid(c.TaskID, 128) || c.Revision < 0 || (c.TaskID == "") != (c.Revision == 0) || len(c.Changes) > 131072 || strings.Contains(c.Changes, "[REDACTED_") {
		return invalid("新建时省略任务编号和版本，编辑时请提供任务编号和当前版本，修改项须填写原始有效值")
	}
	var fields map[string]jsontext.Value
	if json.Unmarshal([]byte(c.Changes), &fields) != nil || len(fields) == 0 {
		return invalid("请用 JSON 对象填写要设置的字段")
	}
	for key, v := range fields {
		if !oneOf(key, "name", "engine", "options", "operation", "runId", "prompt", "cadence", "localTime", "localDate", "weekday", "workflow") || v.Kind() == jsontext.KindNull {
			return invalid("只可设置任务名称、引擎、要求、时间和工作流")
		}
	}
	if fields["operation"] != nil || fields["runId"] != nil {
		var op struct {
			Operation string `json:"operation"`
			RunID     int64  `json:"runId"`
		}
		if c.TaskID == "" || json.Unmarshal([]byte(c.Changes), &op, json.RejectUnknownMembers(true)) != nil || !validCommand(op.Operation, op.RunID) {
			return invalid("请单独提交管理操作并核对运行编号")
		}
	}
	if c.TaskID == "" && fields["workflow"] == nil {
		return invalid("新建任务请填写 workflow.event 和 workflow.actions")
	}
	return nil
}

// 字段级合并。未提到的条件、邮箱范围、视图和操作沿用当前配置，数组整体替换。
func PrepareChange(ctx context.Context, db *sql.DB, c Change, engine string, now time.Time) (Task, error) {
	if err := c.Validate(); err != nil {
		return Task{}, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	t := Task{Engine: engine, Options: &Options{Access: "read"}}
	if c.TaskID != "" {
		source, err := loadTask(tx, c.TaskID)
		if err != nil || source.Revision != c.Revision || source.ProposedBy != "" {
			return Task{}, staleEdit()
		}
		t = editableTask(source)
		t.Edit = &EditTarget{t.ID, t.Revision, t.Enabled}
		t.ID, t.Revision, t.Enabled, t.NextAt = "", 0, false, 0
	}
	if err = json.Unmarshal([]byte(c.Changes), &t, json.RejectUnknownMembers(true)); err != nil || t.Workflow == nil {
		return Task{}, invalid("配置格式有误，请核对字段名称和类型，条件值使用字符串")
	}
	if t.Archived && t.Operation != "restore" {
		return Task{}, invalid("请先恢复任务")
	}
	t.Archived = false
	if err = t.normalize(now); err != nil {
		return Task{}, err
	}
	if t.Operation == "" && t.Cadence == "once" && (t.Edit == nil || t.Edit.Enabled) {
		if next, err := t.next(now); err != nil || next.IsZero() {
			return Task{}, invalid("请选择将来的运行时间")
		}
	}
	if err = t.checkSuggestion(tx); err != nil {
		return Task{}, err
	}
	return t, nil
}

func staleEdit() error {
	return invalid("原任务已变更或已删除，请重新读取后再修改")
}

func (t Task) checkSuggestion(tx *sql.Tx) error {
	if t.Edit != nil {
		var current bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM agent_automations WHERE id=? AND revision=? AND enabled=? AND proposed_by='')`, t.Edit.ID, t.Edit.Revision, t.Edit.Enabled).Scan(&current)
		if err != nil {
			return err
		}
		if !current {
			return staleEdit()
		}
		t.ID = t.Edit.ID
	}
	t.Enabled = true
	if t.Operation != "" {
		return nil
	}
	return t.checkReferences(tx)
}

func ProposeChange(ctx context.Context, db *sql.DB, t Task, now time.Time, source, display string, update func(*sql.Tx, string) error) (Task, error) {
	if t.Workflow == nil || source == "" || display == "" || t.ID != "" || t.Enabled || t.Revision != 0 || t.ProposedBy != "" || t.NextAt != 0 {
		return Task{}, invalid("助手需要提交一份待确认的配置")
	}
	t.ProposedBy = display
	return save(ctx, db, t, now, source, update)
}

// 与正常保存共用并发保护、待执行项失效和授权更新。同一事务内移除已采用的建议。
func (t *Task) applyReview(tx *sql.Tx) error {
	var id string
	var base, revision int
	var enabled bool
	err := tx.QueryRow(`SELECT e.task_id,e.base_revision,a.revision,a.enabled FROM automation_edits e
 JOIN agent_automations a ON a.id=e.task_id WHERE e.proposal_id=? AND a.proposed_by=''`, t.ID).Scan(&id, &base, &revision, &enabled)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if revision != base || t.Enabled != enabled {
		return staleEdit()
	}
	if err = checkChanged(tx.Exec(`DELETE FROM agent_automations WHERE id=? AND revision=? AND proposed_by<>''`, t.ID, t.Revision)); err != nil {
		return err
	}
	t.ID, t.Revision = id, base
	return nil
}
