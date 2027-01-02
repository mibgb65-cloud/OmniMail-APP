package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"omnimail/internal/agentharness"
)

// 本地动作没有模型会话。首次打开时再建立讨论，保留原执行的引擎和回合信息。
func OpenRun(ctx context.Context, db *sql.DB, id int64, engine string) (agentharness.AgentSessionDTO, error) {
	var session agentharness.AgentSessionDTO
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return session, err
	}
	defer tx.Rollback()
	var existing, task, name, status string
	err = tx.QueryRow(`SELECT coalesce(s.id,''),r.task_id,coalesce(a.name,t.name),r.status FROM agent_automation_runs r JOIN agent_automations t ON t.id=r.task_id
 LEFT JOIN automation_activity a ON a.run_id=r.id LEFT JOIN agent_sessions s ON s.id=r.session_id WHERE r.id=?`, id).Scan(&existing, &task, &name, &status)
	if err != nil {
		return session, err
	}
	if existing != "" {
		tx.Rollback()
		return agentharness.GetSession(db, existing)
	}
	if !oneOf(status, "completed", "failed", "cancelled", "skipped", "interrupted") {
		return session, invalid("请等待任务执行结束")
	}
	session, err = agentharness.CreateSession(tx, engine, name, "")
	if err != nil {
		return session, err
	}
	session.AutomationID = task
	if err = checkChanged(tx.Exec(`UPDATE agent_automation_runs SET session_id=? WHERE id=? AND NOT EXISTS(SELECT 1 FROM agent_sessions WHERE id=agent_automation_runs.session_id)`, session.ID, id)); err != nil {
		return session, err
	}
	return session, tx.Commit()
}

// 追问只附带原记录的结构化状态。正文和资料通过引擎原有的会话授权读取。
func (r Run) Summary() string {
	r.Subject, r.SessionID, r.TurnID = "", "", ""
	data, _ := json.Marshal(r)
	return string(data)
}
