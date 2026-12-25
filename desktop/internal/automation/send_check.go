package automation

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/conditions"
	"omnimail/internal/mailproto"
)

// SendCheck 仅把用户配置的检查信息交给写信窗口，授权绑定当前草稿和命中规则的版本。
type SendCheck struct {
	Warnings      []string `json:"warnings"`
	Confirmations []string `json:"confirmations"`
	Blocks        []string `json:"blocks"`
	Version       string   `json:"version"`
	hits          []Task
}

func CheckSend(tx *sql.Tx, account, draft, version string, direct *mailproto.ParsedEmail) (SendCheck, error) {
	check := SendCheck{Warnings: []string{}, Confirmations: []string{}, Blocks: []string{}}
	rows, err := tx.Query(`SELECT ` + taskSelect + ` FROM agent_automations WHERE enabled=1 AND id IN (SELECT task_id FROM automation_specs WHERE event='before_send') ORDER BY id`)
	if err != nil {
		return check, err
	}
	defer rows.Close()
	keys := []string{account, draft, version}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return check, err
		}
		w := t.Workflow
		if !w.allowsAccount(account) {
			continue
		}
		var v conditions.Values
		if direct == nil {
			v, _, err = draftValues(tx, draft, w)
		} else {
			v, err = conditions.Mail(tx, account, direct, w.nodes(), time.Now())
			if err == nil && draft != "" {
				var mode string
				err = tx.QueryRow(`SELECT mode FROM drafts WHERE id=?`, draft).Scan(&mode)
				v.Set("draft_mode", mode)
				v.Set("direction", "out")
				v.Flag("reply", oneOf(mode, "reply", "reply-all"))
				v.Flag("forward", mode == "forward")
			} else if err == nil {
				v.Set("draft_mode", "automatic")
				v.Set("direction", "out")
				v.Flag("automated", true)
			}
		}
		if err != nil {
			return check, err
		}
		v.Time(time.Now())
		if v.First("account") != account || !w.match(v) {
			continue
		}
		if len(w.Actions) != 1 {
			return check, invalid("发送检查配置无效")
		}
		action := w.Actions[0]
		item := t.Name + " · " + action.Target
		switch action.Type {
		case "block":
			check.Blocks = append(check.Blocks, item)
		case "confirm":
			check.Confirmations = append(check.Confirmations, item)
		case "warn":
			check.Warnings = append(check.Warnings, item)
		default:
			return check, invalid("发送检查配置无效")
		}
		check.hits = append(check.hits, t)
		keys = append(keys, t.ID, number(int64(t.Revision)))
	}
	if len(check.Blocks) == 0 && draft != "" {
		check.Version = fingerprint(keys...)
	}
	return check, rows.Err()
}

func (c SendCheck) Enforce(tx *sql.Tx, token, mail string) error {
	if len(c.Blocks) > 0 {
		return invalid("已阻止发送。" + strings.Join(c.Blocks, "\n"))
	}
	if len(c.Confirmations) > 0 && (token == "" || token != c.Version) {
		return invalid("请在写信窗口确认发送。" + strings.Join(c.Confirmations, "\n"))
	}
	if token != "" && token != c.Version {
		return invalid("发送检查已变化，请重新核对")
	}
	now := time.Now().UnixMilli()
	for _, task := range c.hits {
		var id int64
		err := tx.QueryRow(`INSERT INTO agent_automation_runs(task_id,trigger_key,queued_at,status,reason,mail_id) VALUES (?,?,?,'completed',?,?) RETURNING id`, task.ID, "send:"+mail, now, task.Workflow.Actions[0].Type, mail).Scan(&id)
		if err != nil {
			return err
		}
		detail, _ := json.Marshal(Event{Name: "before_send", Object: mail, At: now})
		if _, err = tx.Exec(`INSERT INTO automation_context(run_id,event,due,refs,detail) VALUES (?,'before_send',?,'[]',?)`, id, now, string(detail)); err != nil {
			return err
		}
	}
	return nil
}
