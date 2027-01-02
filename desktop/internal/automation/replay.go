package automation

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"time"
)

// 新任务先保存为暂停并试跑。样本、提案或写入失效时回滚整个确认。
func SaveTrial(ctx context.Context, db *sql.DB, t Task, now time.Time) (Task, error) {
	if t.Edit != nil || t.Operation != "" || t.Archived {
		return Task{}, invalid("请仅对新任务执行保存并试跑")
	}
	t.ProposedBy, t.OriginTurn, t.Enabled = "", "", false
	t.RunID = 0
	return save(ctx, db, t, now, "", func(tx *sql.Tx, id string) error {
		task, err := loadTask(tx, id)
		if err != nil {
			return err
		}
		return trial(tx, task, now.UnixMilli())
	})
}

func replay(tx *sql.Tx, t Task, source, now int64) error {
	if t.Workflow != nil && t.Workflow.Event == "before_send" {
		return invalid("发送检查请从草稿重新发起")
	}
	var mail, refs, detail, event string
	var revision, configRevision int
	var trialRun bool
	err := tx.QueryRow(`SELECT r.mail_id,coalesce(c.refs,'[]'),coalesce(c.detail,'{}'),coalesce(c.event,''),coalesce(a.revision,0),coalesce(a.trial,0),coalesce((SELECT config_revision FROM automation_execution WHERE task_id=r.task_id),0)
 FROM agent_automation_runs r LEFT JOIN automation_context c ON c.run_id=r.id LEFT JOIN automation_activity a ON a.run_id=r.id
 WHERE r.id=? AND r.task_id=? AND r.status IN ('failed','completed','skipped','interrupted','cancelled')
 AND NOT EXISTS(SELECT 1 FROM omni_runs WHERE id=r.turn_id AND status='interrupted')`, source, t.ID).Scan(&mail, &refs, &detail, &event, &revision, &trialRun, &configRevision)
	if err != nil || revision < configRevision || t.Workflow != nil && event != t.Workflow.Event {
		return invalid("任务已修改或记录无法重跑，请按当前配置重新发起")
	}
	if _, err = previousDelivery(tx, t.ID, source, 0, now); err != nil {
		return err
	}
	return enqueueCopy(tx, t, source, now, mail, event, refs, detail, trialRun)
}

// 试运行取最近一封历史样本，保持触发条件复核，跳过全部本地写入和下游任务。
func trial(tx *sql.Tx, t Task, now int64) error {
	w := editableTask(t).Workflow
	var mail string
	var refs []Reference
	event := Event{Name: w.Event, At: now}
	if w.messageEvent() {
		if oneOf(w.Event, "external", "scheduled", "send_failed", "downloaded", "threshold", "thread_burst", "repeated_sender") {
			return invalid("请使用历史匹配预览或原执行记录")
		}
		var preview PreviewResult
		if _, err := selectMessages(tx, "", w, nil, now, &preview); err != nil {
			return err
		}
		if len(preview.Samples) == 0 {
			return invalid("没有可供试运行的匹配邮件")
		}
		mail = preview.Samples[0].ID
		var account string
		if err := tx.QueryRow(`SELECT account_id FROM messages WHERE id=?`, mail).Scan(&account); err != nil {
			return err
		}
		refs = []Reference{{"mail", mail, account}}
		if w.Event == "reminder_due" {
			if err := tx.QueryRow("SELECT due_at FROM reply_reminders WHERE message_id=?", mail).Scan(&event.Value); err != nil {
				return err
			}
		}
	} else if w.Event != "schedule" {
		return invalid("请从历史记录中选择运行对象")
	}
	raw, _ := json.Marshal(refs)
	detail, _ := json.Marshal(event)
	return enqueueCopy(tx, t, 0, now, mail, w.Event, string(raw), string(detail), true)
}

func enqueueCopy(tx *sql.Tx, t Task, source, now int64, mail, event, refs, detail string, trialRun bool) error {
	var id int64
	err := tx.QueryRow(`INSERT INTO agent_automation_runs(task_id,trigger_key,mail_id,queued_at)
 SELECT ?,?,?,? WHERE NOT EXISTS(SELECT 1 FROM automation_activity a JOIN agent_automation_runs r ON r.id=a.run_id
 WHERE r.task_id=? AND a.replay=? AND a.trial=? AND r.status IN ('queued','running','applying','waiting_permission','waiting_input')) RETURNING id`, t.ID, "manual:"+rand.Text(), mail, now, t.ID, source, trialRun).Scan(&id)
	if err == sql.ErrNoRows {
		return invalid("正在运行，请勿重复提交")
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE automation_activity SET replay=?,trial=? WHERE run_id=?`, source, trialRun, id); err != nil {
		return err
	}
	if t.Workflow != nil {
		_, err = tx.Exec(`INSERT INTO automation_context(run_id,event,due,refs,detail) VALUES(?,?,?,?,json_remove(?,'$.Identities'))`, id, event, now, refs, detail)
	}
	return err
}
