package automation

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"omnimail/internal/agentharness"
)

type Run struct {
	Event     string `json:"event"`
	Due       int64  `json:"due"`
	Count     int    `json:"count"`
	ID        int64  `json:"id"`
	TaskID    string `json:"taskId"`
	Manual    bool   `json:"manual"`
	QueuedAt  int64  `json:"queuedAt"`
	Status    string `json:"status"`
	Reason    string `json:"reason"`
	SessionID string `json:"sessionId"`
	TurnID    string `json:"turnId"`
	Subject   string `json:"subject"`
}

func History(ctx context.Context, db *sql.DB) ([]Run, error) {
	rows, err := db.QueryContext(ctx, `SELECT r.id,r.task_id,r.trigger_key LIKE 'manual:%',r.queued_at,r.status,r.reason,
 coalesce(s.id,''),r.turn_id,coalesce(m.subject,''),coalesce(c.event,''),coalesce(c.due,0),coalesce(json_array_length(c.refs),0) FROM agent_automation_runs r
 LEFT JOIN automation_context c ON c.run_id=r.id
 LEFT JOIN agent_sessions s ON s.id=r.session_id LEFT JOIN messages m ON m.id=r.mail_id
 ORDER BY r.status='running' DESC,r.id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		if err = rows.Scan(&r.ID, &r.TaskID, &r.Manual, &r.QueuedAt, &r.Status, &r.Reason, &r.SessionID, &r.TurnID, &r.Subject, &r.Event, &r.Due, &r.Count); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type Job struct {
	Workflow                          *Workflow
	Refs                              []Reference
	Event                             Event
	Name, Status, Notification        string
	Calendar, Reminder, ChangedMail   bool
	MailIDs                           []string
	UserID, Target                    string
	Revision                          uint64
	ID                                int64
	MailID, AccountID, Prompt, TurnID string
	Session                           agentharness.AgentSessionDTO
}

// 领取、创建独立会话及回合一次提交。运行中断后保留记录，避免重复执行已发生的动作。
func Claim(ctx context.Context, db *sql.DB, kb string) (*Job, error) {
	return claimAt(ctx, db, kb, time.Now())
}

func claimAt(ctx context.Context, db *sql.DB, kb string, now time.Time) (*Job, error) {
	var ready bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM agent_automation_runs WHERE status IN ('queued','applying'))`).Scan(&ready); err != nil || !ready {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var job Job
	var taskID string
	err = tx.QueryRow(`UPDATE agent_automation_runs SET status='running' WHERE id=(
 SELECT candidate.id FROM agent_automation_runs candidate WHERE candidate.status IN ('queued','applying')
 AND (NOT EXISTS(SELECT 1 FROM agent_automation_runs WHERE status='running') OR EXISTS(
   SELECT 1 FROM automation_specs s WHERE s.task_id=candidate.task_id AND json_extract(s.spec,'$.actions[0].type')<>'agent'))
 AND NOT EXISTS (SELECT 1 FROM agent_automation_runs pending WHERE pending.task_id=candidate.task_id
 AND (pending.status IN ('waiting_permission','waiting_input') OR EXISTS(SELECT 1 FROM omni_runs o WHERE o.id=pending.turn_id AND o.status='interrupted')))
 ORDER BY candidate.id LIMIT 1)
 RETURNING id,task_id,mail_id,turn_id`).Scan(&job.ID, &taskID, &job.MailID, &job.TurnID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t, err := loadTask(tx, taskID)
	if err != nil {
		return nil, err
	}
	job.Name, job.Prompt, job.Workflow = t.Name, t.Prompt, t.Workflow
	if job.Workflow != nil {
		ok, checkErr := job.refresh(tx, taskID, now, kb)
		switch {
		case checkErr != nil:
			err = job.end(tx, "failed", "source")
		case !ok:
			err = job.end(tx, "skipped", "stale")
		case job.TurnID != "" || !job.Workflow.has("agent"):
			err = job.apply(ctx, tx, now)
		}
		if err != nil {
			return nil, err
		}
		if job.Status != "" {
			return &job, tx.Commit()
		}
		job.Prompt = "触发事件：" + eventTypes[job.Workflow.Event].label + "。\n" + job.Prompt
	} else if job.MailID != "" {
		err = tx.QueryRow(`SELECT account_id FROM messages WHERE id=? AND folder NOT IN ('spam','trash','drafts','sent')`, job.MailID).Scan(&job.AccountID)
		if err == sql.ErrNoRows {
			if err = job.end(tx, "failed", "source"); err != nil {
				return nil, err
			}
			return &job, tx.Commit()
		}
		if err != nil {
			return nil, err
		}
		job.Refs = []Reference{{"mail", job.MailID, job.AccountID}}
	}
	engine := "codex"
	err = tx.QueryRow(`SELECT target,revision FROM omni_automation_settings WHERE task_id=?`, taskID).Scan(&job.Target, &job.Revision)
	if err == nil {
		engine = "omni"
		kb = ""
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	job.Session, err = agentharness.CreateSession(tx, engine, job.Name, kb)
	if err != nil {
		return nil, err
	}
	user, assistant, err := agentharness.BeginTurnTx(tx, job.Session.ID, "", job.Prompt, nil)
	if err != nil {
		return nil, err
	}
	job.UserID, job.TurnID = user.ID, assistant.ID
	if _, err = tx.Exec(`UPDATE agent_automation_runs SET session_id=?,turn_id=? WHERE id=?`, job.Session.ID, job.TurnID, job.ID); err != nil {
		return nil, err
	}
	return &job, tx.Commit()
}

func Finish(ctx context.Context, db *sql.DB, id int64, status string, cause error) error {
	reason := ""
	switch {
	case errors.Is(cause, agentharness.ErrLoginRequired):
		reason = "login"
	case errors.Is(cause, agentharness.ErrMissingExecutable):
		reason = "missing"
	case errors.Is(cause, context.DeadlineExceeded):
		reason = "timeout"
	}
	_, err := db.ExecContext(ctx, `UPDATE agent_automation_runs SET status=`+agentStatus+`,reason=? WHERE id=? AND status='running'`, status, reason, id)
	return err
}

// 在智能体恢复中断回合之后调用，涵盖已保存结果但尚未更新队列就退出的情况。
func Recover(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `UPDATE agent_automation_runs SET status= CASE WHEN EXISTS (SELECT 1 FROM agent_turns t WHERE t.id=agent_automation_runs.turn_id AND t.status='completed') THEN `+successStatus+` ELSE coalesce((SELECT t.status FROM agent_turns t WHERE t.id=agent_automation_runs.turn_id AND t.status IN ('completed','failed')),'interrupted') END
 WHERE (status='running' OR (status='waiting_permission' AND NOT EXISTS (SELECT 1 FROM omni_runs o WHERE o.id=agent_automation_runs.turn_id)))
 AND NOT EXISTS (SELECT 1 FROM omni_runs o WHERE o.id=agent_automation_runs.turn_id AND o.status='running')`)
	return err
}
