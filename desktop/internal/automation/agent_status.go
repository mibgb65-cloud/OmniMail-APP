package automation

import (
	"context"
	"database/sql"
)

// 智能体成功后再进入本地操作队列。此时不能修改规则或向下游报告已完成。
const successStatus = `CASE WHEN EXISTS(SELECT 1 FROM automation_activity WHERE run_id=agent_automation_runs.id AND trial=1) THEN 'completed' WHEN EXISTS(SELECT 1 FROM automation_specs s WHERE s.task_id=agent_automation_runs.task_id AND json_array_length(s.spec,'$.actions')>1) THEN 'applying' ELSE 'completed' END`
const agentStatus = `CASE WHEN ?1='completed' THEN ` + successStatus + ` ELSE ?1 END`

func AgentState(tx *sql.Tx, turn, status string, excluded bool) error {
	reason := ""
	if excluded {
		status, reason = "skipped", "semantic"
	}
	_, err := tx.Exec(`UPDATE agent_automation_runs SET status=`+agentStatus+`,reason=? WHERE turn_id=?`, status, reason, turn)
	return err
}

func CancelPending(ctx context.Context, db *sql.DB, id int64) error {
	return checkChanged(db.ExecContext(ctx, `UPDATE agent_automation_runs SET status='cancelled',reason='user' WHERE id=? AND status IN ('delayed','queued')`, id))
}

// 智能体完成后可能还要执行本地操作，或者语义判断已排除此封邮件。
func TurnStatus(db *sql.DB, turnID, status string) string {
	if status != "completed" {
		return status
	}
	var current string
	if err := db.QueryRow(`SELECT status FROM agent_automation_runs WHERE turn_id=?`, turnID).Scan(&current); err == nil {
		return current
	}
	return status
}
