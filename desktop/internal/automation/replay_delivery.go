package automation

import "database/sql"

// 从原记录或任意一次重跑发起，都核对同一组执行。审批和投递的生命周期可能长于智能体回合。
func previousDelivery(tx *sql.Tx, task string, source, current, now int64) (bool, error) {
	var busy, pending, sent bool
	err := tx.QueryRow(`WITH RECURSIVE ancestors(id, parent) AS (
 SELECT run_id,replay FROM automation_activity WHERE run_id=?1
 UNION SELECT a.run_id,a.replay FROM automation_activity a JOIN ancestors p ON p.parent=a.run_id
 ), family(id) AS (
 SELECT id FROM ancestors
 UNION SELECT a.run_id FROM automation_activity a JOIN family f ON a.replay=f.id
 ) SELECT
 EXISTS(SELECT 1 FROM family f JOIN agent_automation_runs r ON r.id=f.id
 WHERE r.task_id=?2 AND r.id<>?4 AND r.status IN ('queued','running','applying','waiting_permission','waiting_input')),
 EXISTS(SELECT 1 FROM family f JOIN automation_receipts d ON d.run_id=f.id
 JOIN mcp_send_approvals p ON p.draft_id=d.draft WHERE p.state='pending_approval' AND p.expires_at>?3)
 OR EXISTS(SELECT 1 FROM family f JOIN automation_receipts d ON d.run_id=f.id
 JOIN outbox_jobs j ON j.draft_id=d.draft WHERE j.state NOT IN ('sent','canceled')),
 EXISTS(SELECT 1 FROM family f JOIN automation_receipts d ON d.run_id=f.id
 JOIN outbox_jobs j ON j.draft_id=d.draft WHERE j.state='sent')`, source, task, now, current).Scan(&busy, &pending, &sent)
	if err != nil {
		return false, err
	}
	if pending {
		return false, invalid("请先处理这次执行的发件审批或发件箱任务，再重新执行")
	}
	if busy {
		return false, invalid("正在运行，请勿重复提交")
	}
	return sent, nil
}
