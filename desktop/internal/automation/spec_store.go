package automation

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/mailfolders"
)

func (t *Task) validateWorkflow() error {
	w := t.Workflow
	if err := w.validateFilter(); err != nil {
		return err
	}
	if err := w.validateActions(); err != nil {
		return err
	}
	if w.Semantic != "" && (t.Engine != "omni" || !w.has("agent")) {
		return invalid("语义筛选需选择 Omni AI 并配置任务要求")
	}
	if w.has("agent") && t.Prompt == "" {
		return invalid("请填写智能体任务要求")
	}
	if !w.has("agent") {
		t.Engine = "codex"
		t.Prompt = ""
	}
	t.Sender, t.Subject, t.AccountID = "", "", ""
	if w.Event != "schedule" {
		t.Cadence = "event"
		t.LocalDate = ""
		t.LocalTime = ""
		t.Weekday = 0
	} else if !oneOf(t.Cadence, "once", "daily", "weekly", "weekdays", "interval", "monthly") {
		return invalid("请选择可用的定时计划")
	}
	return nil
}

func (t *Task) checkReferences(tx *sql.Tx) error {
	w := t.Workflow
	if w == nil || !t.Enabled {
		return nil
	}
	exists := func(query, id string) error {
		var ok bool
		if err := tx.QueryRow(query, id).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return invalid("关联的邮箱、规则或操作目标已失效，请重新选择")
		}
		return nil
	}
	for _, account := range w.Accounts {
		if err := exists(`SELECT EXISTS(SELECT 1 FROM accounts WHERE id=?)`, account); err != nil {
			return err
		}
	}
	if err := w.checkFolder(tx); err != nil {
		return err
	}
	if w.Event == "external" {
		if err := exists(`SELECT EXISTS(SELECT 1 FROM mcp_clients WHERE id=? AND transport='mcp' AND revoked_at IS NULL AND 'run_automation' IN (SELECT value FROM json_each(scopes_json)))`, w.Target); err != nil {
			return invalid("请选择已获运行权限的 MCP 客户端")
		}
	}
	if w.Event == "rule_hit" {
		var account string
		if err := tx.QueryRow(`SELECT account_scope FROM inbox_rules WHERE id=? AND enabled=1`, w.Target).Scan(&account); err != nil {
			return invalid("请选择已启用的收件规则")
		}
		if account != "all" && !w.allowsAccount(account) {
			return invalid("所选邮箱与收件规则范围不匹配，请重新选择规则")
		}
	}
	if strings.HasPrefix(w.Event, "task_") {
		source := w.Target
		for depth := 0; source != ""; depth++ {
			if source == t.ID || depth >= 16 {
				return invalid("任务之间不能循环触发或超过 16 层")
			}
			var spec string
			err := tx.QueryRow(`SELECT coalesce(s.spec,'') FROM agent_automations a LEFT JOIN automation_specs s ON a.id=s.task_id WHERE a.id=? AND a.proposed_by=''`, source).Scan(&spec)
			if err != nil {
				return invalid("请选择已有的任务")
			}
			var other Workflow
			if spec == "" || json.Unmarshal([]byte(spec), &other) != nil || !strings.HasPrefix(other.Event, "task_") {
				break
			}
			source = other.Target
		}
	}
	checkLabel := func(id string) error { return exists(`SELECT EXISTS(SELECT 1 FROM labels WHERE id=?)`, id) }
	if oneOf(w.Event, "label_add", "label_remove") {
		if err := checkLabel(w.Target); err != nil {
			return err
		}
	}
	for _, action := range w.Actions {
		switch action.Type {
		case "move":
			if oneOf(action.Target, "archive", "inbox") {
				continue
			}
			if len(w.Accounts) != 1 {
				return invalid("移动到自定义文件夹时请选择一个邮箱")
			}
			if err := mailfolders.CheckTarget(tx, w.Accounts[0], action.Target); err != nil {
				return err
			}
		case "add_label", "remove_label":
			if err := checkLabel(action.Target); err != nil {
				return err
			}
		}
	}
	return nil
}

func storeSpec(tx *sql.Tx, t Task, now int64) error {
	if _, err := tx.Exec(`DELETE FROM automation_specs WHERE task_id=?`, t.ID); err != nil {
		return err
	}
	if t.Workflow == nil {
		return nil
	}
	raw, err := json.Marshal(t.Workflow)
	if err != nil {
		return err
	}
	if len(raw) > 131072 {
		return invalid("自动化规则过长")
	}
	_, err = tx.Exec(`INSERT INTO automation_specs(task_id,event,spec,start_at) VALUES (?,?,?,?)`, t.ID, t.Workflow.Event, string(raw), now)
	return err
}

func nextMonth(after time.Time, clock time.Time, day int) (time.Time, error) {
	if day < -2 || day == 0 || day > 31 {
		return time.Time{}, invalid("请选择每月的执行日期")
	}
	for offset := 0; offset < 14; offset++ {
		first := time.Date(after.Year(), after.Month()+time.Month(offset), 1, clock.Hour(), clock.Minute(), 0, 0, after.Location())
		at := first.AddDate(0, 0, day-1)
		if day < 0 {
			at = first.AddDate(0, 1, -1)
		}
		if day == -2 {
			for at.Weekday() == time.Saturday || at.Weekday() == time.Sunday {
				at = at.AddDate(0, 0, -1)
			}
		}
		if at.Month() == first.Month() && at.After(after) && at.Hour() == clock.Hour() {
			return at, nil
		}
	}
	return time.Time{}, invalid("无法计算每月执行日期")
}
