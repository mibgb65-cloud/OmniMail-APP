package automation

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"time"
)

const columns = `id,revision,name,prompt,enabled,cadence,local_time,local_date,weekday,account_id,sender,subject,next_at,proposed_by`

const taskSelect = columns + `,CASE WHEN EXISTS(SELECT 1 FROM omni_automation_settings o WHERE o.task_id=agent_automations.id) THEN 'omni' ELSE 'codex' END,coalesce((SELECT spec FROM automation_specs s WHERE s.task_id=agent_automations.id),''),
 coalesce((SELECT json_object('id',task_id,'revision',base_revision,'enabled',json(CASE original.enabled WHEN 1 THEN 'true' ELSE 'false' END)) FROM automation_edits e JOIN agent_automations original ON e.task_id=original.id WHERE e.proposal_id=agent_automations.id),'')` + executionSelect

func scanTask(row interface{ Scan(...any) error }) (Task, error) {
	var t Task
	var spec, edit, execution string
	err := row.Scan(&t.ID, &t.Revision, &t.Name, &t.Prompt, &t.Enabled, &t.Cadence, &t.LocalTime, &t.LocalDate, &t.Weekday, &t.AccountID, &t.Sender, &t.Subject, &t.NextAt, &t.ProposedBy, &t.Engine, &spec, &edit, &execution)
	if err == nil && execution != "" {
		err = json.Unmarshal([]byte(execution), &t)
	}
	if err == nil && edit != "" {
		err = json.Unmarshal([]byte(edit), &t.Edit)
	}
	if err == nil && spec != "" {
		err = json.Unmarshal([]byte(spec), &t.Workflow)
	}
	return t, err
}

func List(ctx context.Context, db *sql.DB) ([]Task, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+taskSelect+` FROM agent_automations ORDER BY updated_at DESC,rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, task)
	}
	return out, rows.Err()
}

func Save(ctx context.Context, db *sql.DB, t Task, now time.Time) (Task, error) {
	t.ProposedBy, t.Edit = "", nil
	t.Operation, t.RunID, t.OriginTurn = "", 0, ""
	return save(ctx, db, t, now, "", nil)
}

// 插件只能提交待确认的任务。相同客户端重试时复用首次提交，禁止更新已保存的任务。
func Propose(ctx context.Context, db *sql.DB, t Task, now time.Time, clientID, clientName string) (Task, error) {
	return ProposeWithUpdate(ctx, db, t, now, clientID, clientName, nil)
}

// 交互式提案和来源记录同一事务写入，失败时一起回滚。
func ProposeWithUpdate(ctx context.Context, db *sql.DB, t Task, now time.Time, clientID, clientName string, update func(*sql.Tx) error) (Task, error) {
	if t.Operation != "" || t.RunID != 0 || t.OriginTurn != "" || t.Archived || t.Options != nil || t.Workflow != nil || t.Edit != nil || clientName == "" || clientID == "" || t.ID != "" || t.Revision != 0 || t.Enabled || t.NextAt != 0 || t.ProposedBy != "" {
		return Task{}, invalid("插件只能提交新任务供用户确认")
	}
	t.ProposedBy = clientName
	return save(ctx, db, t, now, clientID, func(tx *sql.Tx, _ string) error {
		if update != nil {
			return update(tx)
		}
		return nil
	})
}

func save(ctx context.Context, db *sql.DB, t Task, now time.Time, clientID string, update func(*sql.Tx, string) error) (Task, error) {
	if err := t.normalize(now); err != nil {
		return Task{}, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	if clientID == "" && t.ID != "" {
		if update != nil {
			var proposed bool
			err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM agent_automations a WHERE id=? AND proposed_by<>'' AND NOT EXISTS(SELECT 1 FROM automation_edits WHERE proposal_id=a.id))`, t.ID).Scan(&proposed)
			if err != nil || !proposed {
				return Task{}, staleEdit()
			}
		}
		if err = checkReviewType(tx, t.ID); err != nil {
			return Task{}, err
		}
		if err = t.applyReview(tx); err != nil {
			return Task{}, err
		}
	} else if clientID != "" && (t.Workflow != nil || t.Edit != nil) {
		if err = t.checkSuggestion(tx); err != nil {
			return Task{}, err
		}
	}
	if err = t.checkReferences(tx); err != nil {
		return Task{}, err
	}
	if t.AccountID != "" && (t.Enabled || clientID != "") {
		var found bool
		if err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM accounts WHERE id=?)`, t.AccountID).Scan(&found); err != nil {
			return Task{}, err
		}
		if !found {
			return Task{}, invalid("收件账户已失效，请重新选择")
		}
	}
	if t.ID == "" {
		t.ID = "auto-" + rand.Text()
		if clientID != "" {
			t.ID = clientID
			payload, _ := json.Marshal(t)
			hash := sha256.Sum256(payload)
			t.ID = "proposal-" + hex.EncodeToString(hash[:])
		}
		var result sql.Result
		result, err = tx.Exec(`INSERT INTO agent_automations(`+columns+`,updated_at) VALUES (?,1,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`,
			t.ID, t.Name, t.Prompt, t.Enabled, t.Cadence, t.LocalTime, t.LocalDate, t.Weekday, t.AccountID, t.Sender, t.Subject, t.NextAt, t.ProposedBy, now.UnixMilli())
		if err == nil && clientID != "" {
			if n, _ := result.RowsAffected(); n == 0 {
				return Task{}, nil
			}
		}
	} else {
		result, updateErr := tx.Exec(`UPDATE agent_automations SET revision=revision+1,proposed_by='',name=?,prompt=?,enabled=?,cadence=?,
   local_time=?,local_date=?,weekday=?,account_id=?,sender=?,subject=?,next_at=?,updated_at=? WHERE id=? AND revision=?
   AND NOT EXISTS(SELECT 1 FROM agent_automation_runs WHERE task_id=? AND (status IN ('running','applying','waiting_permission','waiting_input') OR EXISTS(SELECT 1 FROM omni_runs o WHERE o.id=agent_automation_runs.turn_id AND o.status='interrupted')))`,
			t.Name, t.Prompt, t.Enabled, t.Cadence, t.LocalTime, t.LocalDate, t.Weekday, t.AccountID, t.Sender, t.Subject, t.NextAt, now.UnixMilli(), t.ID, t.Revision, t.ID)
		if err = checkChanged(result, updateErr); err != nil {
			return Task{}, err
		}
		// 条件或授权变化后，旧事件不能套用新指令。
		_, err = tx.Exec(`UPDATE agent_automation_runs SET status='interrupted',reason='changed' WHERE task_id=? AND status IN ('queued','delayed','review')`, t.ID)
	}
	if err != nil {
		return Task{}, err
	}
	if err = storeExecution(tx, t, true); err != nil {
		return Task{}, err
	}
	if err = storeSpec(tx, t, now.UnixMilli()); err != nil {
		return Task{}, err
	}
	if t.Engine == "omni" {
		// 暂停或局部修改时前端不回传模型绑定，保留已保存的目标与共享版本。
		_, err = tx.Exec(`INSERT INTO omni_automation_settings(task_id,target,revision) VALUES(?,?,?)
 ON CONFLICT(task_id) DO UPDATE SET target=CASE WHEN excluded.target<>'' THEN excluded.target ELSE target END,
 revision=CASE WHEN excluded.target<>'' THEN excluded.revision ELSE revision END`, t.ID, t.ModelTarget, t.ScopeVersion)
	} else {
		_, err = tx.Exec(`DELETE FROM omni_automation_settings WHERE task_id=?`, t.ID)
	}
	if err != nil {
		return Task{}, err
	}
	if t.Edit != nil {
		if _, err = tx.Exec(`INSERT INTO automation_edits(proposal_id,task_id,base_revision) VALUES(?,?,?)`, t.ID, t.Edit.ID, t.Edit.Revision); err != nil {
			return Task{}, err
		}
	}
	if update != nil {
		if err = update(tx, t.ID); err != nil {
			return Task{}, err
		}
	}
	t.Revision++
	return t, tx.Commit()
}

func Delete(ctx context.Context, db *sql.DB, id string, revision int) error {
	return checkChanged(db.ExecContext(ctx, `DELETE FROM agent_automations WHERE id=? AND revision=? AND NOT EXISTS(
  SELECT 1 FROM agent_automation_runs WHERE task_id=? AND (status IN ('running','applying','waiting_permission','waiting_input') OR EXISTS(SELECT 1 FROM omni_runs o WHERE o.id=agent_automation_runs.turn_id AND o.status='interrupted')))`, id, revision, id))
}

func checkChanged(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		return invalid("任务已更新或正在运行，请刷新后再试")
	}
	return err
}
