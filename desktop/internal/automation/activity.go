package automation

import (
	"context"
	"database/sql"
	"encoding/json"
)

type Receipt struct {
	DraftID    string `json:"draftId,omitempty"`
	ApprovalID string `json:"approvalId,omitempty"`
	State      string `json:"state,omitempty"`
	JobID      string `json:"jobId,omitempty"`
}

type Run struct {
	Changed  bool      `json:"changed,omitempty"`
	Name     string    `json:"name,omitempty"`
	Revision int       `json:"revision,omitempty"`
	Started  int64     `json:"started,omitempty"`
	Finished int64     `json:"finished,omitempty"`
	Engine   string    `json:"engine,omitempty"`
	Model    string    `json:"model,omitempty"`
	Provider string    `json:"provider,omitempty"`
	Effort   string    `json:"effort,omitempty"`
	Replay   int64     `json:"replay,omitempty"`
	Trial    bool      `json:"trial,omitempty"`
	Actions  []string  `json:"actions,omitempty"`
	Receipts []Receipt `json:"receipts,omitempty"`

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

func RecordModel(db *sql.DB, id int64, provider, model, effort string) error {
	_, err := db.Exec(`UPDATE automation_activity SET provider=?,model=?,effort=? WHERE run_id=?`, provider, model, effort, id)
	return err
}

func History(ctx context.Context, db *sql.DB) ([]Run, error) { return HistoryPage(ctx, db, "", 0) }

func HistoryPage(ctx context.Context, db *sql.DB, task string, before int64) ([]Run, error) {
	return history(ctx, db, task, before, "")
}

func SessionRun(ctx context.Context, db *sql.DB, session string) (*Run, error) {
	if session == "" || !valid(session, 128) {
		return nil, invalid("请核对会话编号")
	}
	rows, err := history(ctx, db, "", 0, session)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func history(ctx context.Context, db *sql.DB, task string, before int64, session string) ([]Run, error) {
	if !valid(task, 128) || before < 0 {
		return nil, invalid("请核对任务或分页位置")
	}
	order := "ORDER BY r.id DESC LIMIT 100"
	if task == "" && before == 0 {
		order = "ORDER BY r.status='running' DESC,r.id DESC LIMIT 100"
	}
	filter := ` WHERE (?1='' OR r.task_id=?1) AND (?2=0 OR r.id<?2) `
	args := []any{task, before}
	if session != "" {
		filter = ` WHERE r.session_id=? AND r.session_id<>'' `
		args = []any{session}
		order = "LIMIT 1"
	}
	rows, err := db.QueryContext(ctx, `SELECT r.id,r.task_id,r.trigger_key LIKE 'manual:%',r.queued_at,r.status,r.reason,
 coalesce(s.id,''),r.turn_id,coalesce(m.subject,''),coalesce(c.event,''),coalesce(c.due,0),coalesce(json_array_length(c.refs),0),
 coalesce(a.revision,0)<coalesce((SELECT config_revision FROM automation_execution WHERE task_id=r.task_id),0),coalesce(a.name,''),coalesce(a.revision,0),coalesce(a.started,0),coalesce(a.finished,0),coalesce(nullif(a.engine,''),CASE WHEN r.turn_id<>'' THEN s.engine END,''),coalesce(a.model,''),coalesce(a.provider,''),coalesce(a.effort,''),coalesce(a.replay,0),coalesce(a.trial,0),coalesce(a.actions,'[]'),
 (SELECT json_group_array(json_object('draftId',d.draft,'approvalId',d.approval,'state',coalesce(j.state,CASE WHEN p.state='pending_approval' AND p.expires_at<=unixepoch('subsec')*1000 THEN 'expired' ELSE p.state END,CASE WHEN d.approval<>'' OR NOT EXISTS(SELECT 1 FROM drafts WHERE id=d.draft) THEN 'unknown' ELSE 'draft' END),'jobId',coalesce(j.id,p.outbox_job_id,'')))
 FROM automation_receipts d LEFT JOIN mcp_send_approvals p ON p.id=d.approval
 LEFT JOIN outbox_jobs j ON j.id=CASE WHEN p.id IS NOT NULL THEN p.outbox_job_id ELSE (SELECT id FROM outbox_jobs WHERE draft_id=d.draft ORDER BY created_at DESC LIMIT 1) END
 WHERE d.run_id=r.id AND (d.approval<>'' OR NOT EXISTS(SELECT 1 FROM automation_receipts x WHERE x.run_id=d.run_id AND x.draft=d.draft AND x.approval<>'')))
 FROM agent_automation_runs r LEFT JOIN automation_activity a ON a.run_id=r.id LEFT JOIN automation_context c ON c.run_id=r.id
 LEFT JOIN agent_sessions s ON s.id=r.session_id LEFT JOIN messages m ON m.id=r.mail_id
 `+filter+order, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		var actions, receipts string
		if err = rows.Scan(&r.ID, &r.TaskID, &r.Manual, &r.QueuedAt, &r.Status, &r.Reason, &r.SessionID, &r.TurnID, &r.Subject, &r.Event, &r.Due, &r.Count, &r.Changed, &r.Name, &r.Revision, &r.Started, &r.Finished, &r.Engine, &r.Model, &r.Provider, &r.Effort, &r.Replay, &r.Trial, &actions, &receipts); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(actions), &r.Actions); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(receipts), &r.Receipts); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
