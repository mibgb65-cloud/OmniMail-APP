package automation

import (
	"context"
	"database/sql"
	"time"
)

func validCommand(op string, run int64) bool {
	return run == 0 && oneOf(op, "pause", "resume", "archive", "restore", "run", "trial") || run > 0 && oneOf(op, "retry", "cancel")
}

func checkReviewType(tx *sql.Tx, id string) error {
	var command bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM automation_execution WHERE task_id=? AND operation<>'')`, id).Scan(&command); err != nil {
		return err
	}
	if command {
		return invalid("请在对话中确认管理操作")
	}
	return nil
}

// 管理建议只保存操作和原版本。确认时从数据库重读目标，原子地消费建议和提交操作。
func Manage(ctx context.Context, db *sql.DB, id string, revision int, op string, run int64, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	t, err := loadTask(tx, id)
	if err != nil || t.Revision != revision {
		return staleEdit()
	}
	if op == "approve" && t.ProposedBy != "" && t.Edit != nil {
		op, run = t.Operation, t.RunID
		revision = t.Edit.Revision
		t, err = loadTask(tx, t.Edit.ID)
		if err != nil || t.Revision != revision {
			return staleEdit()
		}
		if err = checkChanged(tx.Exec(`DELETE FROM agent_automations WHERE id=? AND proposed_by<>''`, id)); err != nil {
			return err
		}
	}
	if !validCommand(op, run) || t.ProposedBy != "" || t.Archived != (op == "restore") {
		return invalid("请核对任务状态和操作")
	}
	switch op {
	case "run":
		err = runNow(ctx, tx, t.ID, t.Revision, now.UnixMilli())
	case "trial":
		err = trial(tx, t, now.UnixMilli())
	case "retry":
		err = replay(tx, t, run, now.UnixMilli())
	case "cancel":
		err = checkChanged(tx.Exec(`UPDATE agent_automation_runs SET status='cancelled',reason='user' WHERE id=? AND task_id=? AND status IN ('delayed','queued')`, run, t.ID))
	default:
		err = changeState(tx, t, op, now)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func changeState(tx *sql.Tx, t Task, op string, now time.Time) error {
	if op == "resume" && t.Enabled || op == "pause" && !t.Enabled {
		return staleEdit()
	}
	t.Archived = op == "archive"
	t.Enabled = op == "resume"
	t.NextAt = 0
	if t.Enabled {
		if t.Engine == "omni" && t.UsesAgent() {
			var bound bool
			if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM omni_automation_settings WHERE task_id=? AND target<>'')", t.ID).Scan(&bound); err != nil || !bound {
				return invalid("请编辑任务并确认模型授权后再恢复")
			}
		}
		if err := t.checkReferences(tx); err != nil {
			return err
		}
		if t.Cadence != "event" && t.Cadence != "mail" {
			next, err := t.next(now)
			if err != nil || next.IsZero() {
				return invalid("请先修改到期的计划")
			}
			t.NextAt = next.UnixMilli()
		}
	}
	err := checkChanged(tx.Exec(`UPDATE agent_automations SET enabled=?,next_at=?,revision=revision+1,updated_at=? WHERE id=? AND revision=?
 AND NOT EXISTS(SELECT 1 FROM agent_automation_runs WHERE task_id=? AND (status IN ('running','applying','waiting_permission','waiting_input') OR EXISTS(SELECT 1 FROM omni_runs o WHERE o.id=agent_automation_runs.turn_id AND o.status='interrupted')))`, t.Enabled, t.NextAt, now.UnixMilli(), t.ID, t.Revision, t.ID))
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE agent_automation_runs SET status='interrupted',reason='changed' WHERE task_id=? AND status IN ('delayed','queued','review')`, t.ID); err != nil {
		return err
	}
	if err = storeSpec(tx, t, now.UnixMilli()); err != nil {
		return err
	}
	return storeExecution(tx, t, false)
}
