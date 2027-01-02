package automation

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"omnimail/internal/agentharness"
)

type Job struct {
	Options                           *Options
	Trial                             bool
	Workflow                          *Workflow
	Refs                              []Reference
	Event                             Event
	Name, Status, Notification        string
	Calendar, Reminder, ChangedMail   bool
	MailIDs                           []string
	FilingTarget                      string
	FiledMailIDs                      []string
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
	job.Options = t.Options
	var source int64
	if err = tx.QueryRow(`SELECT coalesce(a.trial,0),coalesce(a.replay,0) FROM agent_automation_runs r LEFT JOIN automation_activity a ON r.id=a.run_id WHERE r.id=?`, job.ID).Scan(&job.Trial, &source); err != nil {
		return nil, err
	}
	if source > 0 && job.TurnID == "" && t.UsesAgent() && !job.Trial {
		sent, err := previousDelivery(tx, taskID, source, job.ID, now.UnixMilli())
		if err != nil {
			if err = job.end(tx, "skipped", "delivery"); err != nil {
				return nil, err
			}
			return &job, tx.Commit()
		}
		if sent {
			if job.Options != nil && job.Options.Access == "write" {
				job.Options.Access = "read"
			}
			job.Prompt = "本次为只读复核。请仅返回分析和分类结论，引用所读来源。先前已有发信成功回执，跳过原指令中的全部写入要求，回答中省略操作状态。工作流后续的本地操作由系统执行。原任务如下。\n" + job.Prompt
		}
	}
	if job.Trial {
		job.Prompt = "只读试运行。只分析资料并说明预计结果，禁止执行任何写操作或命令。\n" + job.Prompt
	}
	if job.Workflow != nil {
		applyActions := job.TurnID != "" || !job.Workflow.has("agent")
		if source == 0 && !job.Trial && applyActions {
			job.FilingTarget = job.Workflow.filingTarget()
		}
		ok, checkErr := job.refresh(tx, taskID, now, kb)
		switch {
		case checkErr != nil:
			err = job.end(tx, "failed", "source")
		case !ok:
			err = job.end(tx, "skipped", "stale")
		case applyActions:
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
	engine := t.Engine
	err = tx.QueryRow(`SELECT target,revision FROM omni_automation_settings WHERE task_id=?`, taskID).Scan(&job.Target, &job.Revision)
	if engine == "omni" && err != nil {
		return nil, err
	}
	if err == nil {
		engine = "omni"
		kb = ""
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if job.Trial {
		kb = ""
	}
	if _, err = tx.Exec(`UPDATE automation_activity SET engine=? WHERE run_id=?`, engine, job.ID); err != nil {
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
