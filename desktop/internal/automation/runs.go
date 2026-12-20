package automation

import (
	"context"
	"database/sql"
	"errors"

	"omnimail/internal/agentharness"
)

type Run struct {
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
 coalesce(s.id,''),r.turn_id,coalesce(m.subject,'') FROM agent_automation_runs r
 LEFT JOIN agent_sessions s ON s.id=r.session_id LEFT JOIN messages m ON m.id=r.mail_id
 ORDER BY r.status='running' DESC,r.id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		if err = rows.Scan(&r.ID, &r.TaskID, &r.Manual, &r.QueuedAt, &r.Status, &r.Reason, &r.SessionID, &r.TurnID, &r.Subject); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type Job struct {
	ID                                int64
	MailID, AccountID, Prompt, TurnID string
	Session                           agentharness.AgentSessionDTO
}

// 领取、创建独立会话及回合一次提交。运行中断后保留记录，避免重复执行已发生的动作。
func Claim(ctx context.Context, db *sql.DB, kb string) (*Job, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var job Job
	var taskID, name string
	err = tx.QueryRow(`UPDATE agent_automation_runs SET status='running' WHERE id=(
 SELECT id FROM agent_automation_runs WHERE status='queued' ORDER BY id LIMIT 1)
 AND NOT EXISTS(SELECT 1 FROM agent_automation_runs WHERE status='running')
 RETURNING id,task_id,mail_id`).Scan(&job.ID, &taskID, &job.MailID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = tx.QueryRow(`SELECT name,prompt FROM agent_automations WHERE id=?`, taskID).Scan(&name, &job.Prompt); err != nil {
		return nil, err
	}
	if job.MailID != "" {
		err = tx.QueryRow(`SELECT account_id FROM messages WHERE id=? AND folder NOT IN ('spam','trash','drafts','sent')`, job.MailID).Scan(&job.AccountID)
		if err == sql.ErrNoRows {
			if _, err = tx.Exec(`UPDATE agent_automation_runs SET status='failed',reason='source' WHERE id=?`, job.ID); err != nil {
				return nil, err
			}
			return &job, tx.Commit()
		}
		if err != nil {
			return nil, err
		}
	}
	job.Session, err = agentharness.CreateSession(tx, "codex", name, kb)
	if err != nil {
		return nil, err
	}
	_, assistant, err := agentharness.BeginTurnTx(tx, job.Session.ID, "", job.Prompt)
	if err != nil {
		return nil, err
	}
	job.TurnID = assistant.ID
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
	_, err := db.ExecContext(ctx, `UPDATE agent_automation_runs SET status=?,reason=? WHERE id=? AND status='running'`, status, reason, id)
	return err
}

// 在智能体恢复中断回合之后调用，涵盖已保存结果但尚未更新队列就退出的情况。
func Recover(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `UPDATE agent_automation_runs AS r SET status=coalesce((
 SELECT t.status FROM agent_turns t WHERE t.id=r.turn_id AND t.status IN ('completed','failed')),'interrupted') WHERE r.status='running'`)
	return err
}
