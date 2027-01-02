package automation

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// EnqueueMail 与新邮件一起提交。相同账户的同一封信重新同步时使用同一事件标识。
func EnqueueMail(tx *sql.Tx, account, id, rfcID, sender, subject string, now int64) (bool, error) {
	sender = strings.ToLower(strings.TrimSpace(sender))
	if sender == "" {
		return false, nil
	}
	key := "mail:" + id
	if rfcID != "" {
		digest := sha256.Sum256([]byte(account + "\x00" + rfcID))
		key = "rfc:" + hex.EncodeToString(digest[:])
	}
	res, err := tx.Exec(`INSERT INTO agent_automation_runs(task_id,trigger_key,mail_id,queued_at)
 SELECT id,?,?,? FROM agent_automations WHERE enabled=1 AND cadence='mail' AND sender=?
 AND (account_id='' OR account_id=?) AND (subject='' OR instr(?,lower(subject))>0)
 ON CONFLICT(task_id,trigger_key) DO NOTHING`, key, id, now, sender, account, strings.ToLower(subject))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// Schedule 休眠或关机期间错过多轮时，只补一次。推进下次时间和写入队列同成同败。
func Schedule(ctx context.Context, db *sql.DB, now time.Time) (time.Duration, error) {
	wait := time.Minute
	for {
		task, err := scanTask(db.QueryRowContext(ctx, `SELECT `+taskSelect+` FROM agent_automations WHERE enabled=1 AND next_at>0 ORDER BY next_at,id LIMIT 1`))
		if err == sql.ErrNoRows {
			return wait, nil
		}
		if err != nil {
			return wait, err
		}
		if remaining := time.UnixMilli(task.NextAt).Sub(now); remaining > 0 {
			return min(wait, remaining), nil
		}
		next, err := task.next(now)
		if err != nil {
			return wait, err
		}
		var nextMs int64
		if !next.IsZero() {
			nextMs = next.UnixMilli()
		}
		if err = queueTime(ctx, db, task, now.UnixMilli(), nextMs); err != nil {
			return wait, err
		}
	}
}

func queueTime(ctx context.Context, db *sql.DB, t Task, now, next int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE agent_automations SET next_at=?,enabled=?,revision=revision+? WHERE id=? AND revision=? AND next_at=? AND enabled=1`, next, next > 0, next == 0, t.ID, t.Revision, t.NextAt)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err
	}
	key := "time:" + strconv.FormatInt(t.NextAt, 10)
	if t.Workflow != nil {
		err = scheduledMail(tx, t, key, now)
	} else {
		_, err = tx.Exec(`INSERT INTO agent_automation_runs(task_id,trigger_key,queued_at) VALUES(?,?,?) ON CONFLICT(task_id,trigger_key) DO NOTHING`, t.ID, key, now)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// 手动运行计划不移动下次触发时间，也不能绕过来信条件。
func RunNow(ctx context.Context, db *sql.DB, id string, revision int, now int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = runNow(ctx, tx, id, revision, now); err != nil {
		return err
	}
	return tx.Commit()
}

func runNow(ctx context.Context, tx *sql.Tx, id string, revision int, now int64) error {
	t, err := loadTask(tx, id)
	if err != nil {
		return err
	}
	if t.Archived {
		return invalid("请先恢复已归档的任务")
	}
	if t.Workflow != nil {
		if t.Workflow.Event != "schedule" || t.ProposedBy != "" || t.Revision != revision {
			return invalid("请选择可立即执行的计划")
		}
		var busy bool
		if err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM agent_automation_runs WHERE task_id=? AND status IN ('queued','running','waiting_permission','waiting_input','delayed'))`, id).Scan(&busy); err != nil {
			return err
		}
		if busy {
			return invalid("任务正在执行")
		}
		if err = scheduledMail(tx, t, "manual:"+rand.Text(), now); err != nil {
			return err
		}
		return nil
	}
	err = checkChanged(tx.ExecContext(ctx, `INSERT INTO agent_automation_runs(task_id,trigger_key,queued_at)
 SELECT id,'manual:'||lower(hex(randomblob(16))),? FROM agent_automations WHERE id=? AND revision=? AND proposed_by='' AND cadence<>'mail'
 AND NOT EXISTS (SELECT 1 FROM agent_automation_runs WHERE task_id=? AND (status IN ('queued','running','waiting_input','waiting_permission') OR EXISTS(SELECT 1 FROM omni_runs o WHERE o.id=agent_automation_runs.turn_id AND o.status='interrupted')))`, now, id, revision, id))
	return err
}
