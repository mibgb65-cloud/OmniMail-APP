package omniagent

import (
	"database/sql"
	"encoding/json"
	"time"

	"omnimail/internal/agentharness"
)

// 清空单封问答时剔除依赖整组引用的派生记忆。递增序号阻断清空前已发出的结果。
func ForgetChat(tx *sql.Tx, mailID string) ([]*Run, error) {
	// 已经整理过的会话即使未附上单封问答，也可能记住这封邮件。
	// 等待首次授权且尚未接触历史的独立任务可以继续。
	rows, err := tx.Query(`SELECT id,session_id,status,seq,checkpoint FROM omni_runs r
        WHERE (json_extract(r.checkpoint,'$.History')=1 OR r.status='completed'
          OR json_extract(r.checkpoint,'$.Prepared')=1 OR r.memory<>'') AND EXISTS (
          SELECT 1 FROM (
            SELECT value FROM json_each(r.checkpoint,'$.Sources')
            UNION ALL SELECT value FROM json_each(r.checkpoint,'$.Extra')
          ) s WHERE json_extract(s.value,'$.Kind')='mail' AND json_extract(s.value,'$.ID')=?)`, mailID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var affected []*Run
	for rows.Next() {
		r := new(Run)
		var checkpoint string
		if err = rows.Scan(&r.ID, &r.Session, &r.Status, &r.Seq, &checkpoint); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(checkpoint), &r.State); err != nil {
			return nil, err
		}
		affected = append(affected, r)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for _, r := range affected {
		if err = forgetRun(tx, r); err != nil {
			return nil, err
		}
	}
	return affected, nil
}

func forgetRun(tx *sql.Tx, r *Run) error {
	switch r.Status {
	case "running", "waiting_permission", "waiting_input", "interrupted":
		r.Status = "cancelled"
	default:
		// 历史记录只需更新记忆和审批状态。只有本次停止的任务需要替换正文。
		r.HadEnded = true
	}
	r.Seq++
	p := r.Progress
	p.Seq = r.Seq
	p.StartedAt, p.ActiveTool = 0, ""
	p.Waiting, p.Replies, p.Proposals = nil, nil, nil
	p.Notes, p.Recall, p.Summary, p.MemoryCount = nil, nil, "", 0
	r.Traces = p.Trace
	r.State = State{Background: r.Background, Progress: p, Fingerprint: r.Fingerprint}
	checkpoint, err := json.Marshal(r.State)
	if err != nil {
		return err
	}
	progress, err := json.Marshal(agentharness.CodexProgress{Omni: &p})
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	if _, err = tx.Exec(`UPDATE omni_runs SET status=?,seq=?,scope='cleared-'||id,memory='',checkpoint=?,updated_at=? WHERE id=?`, r.Status, r.Seq, string(checkpoint), now, r.ID); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE agent_turns SET status=?,progress_json=?,content=CASE WHEN status IN ('running','waiting_permission','waiting_input','interrupted') THEN '已清空关联问答，任务已停止。' ELSE content END WHERE id=?`, r.Status, string(progress), r.ID); err != nil {
		return err
	}
	if r.Background {
		if _, err = tx.Exec(`UPDATE agent_automation_runs SET status=? WHERE turn_id=?`, r.Status, r.ID); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`UPDATE mcp_send_approvals SET state='rejected',resolved_at=? WHERE state='pending_approval' AND id IN (SELECT approval_id FROM omni_actions WHERE run_id=?)`, now, r.ID)
	return err
}
