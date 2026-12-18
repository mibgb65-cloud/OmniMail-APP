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

func scanTask(row interface{ Scan(...any) error }) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.Revision, &t.Name, &t.Prompt, &t.Enabled, &t.Cadence, &t.LocalTime, &t.LocalDate, &t.Weekday, &t.AccountID, &t.Sender, &t.Subject, &t.NextAt, &t.ProposedBy)
	return t, err
}

func List(ctx context.Context, db *sql.DB) ([]Task, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+columns+` FROM agent_automations ORDER BY updated_at DESC,rowid DESC`)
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
	t.ProposedBy = ""
	return save(ctx, db, t, now, "")
}

// 插件只能提交待确认的任务。相同客户端重试时复用首次提交，禁止更新已保存的任务。
func Propose(ctx context.Context, db *sql.DB, t Task, now time.Time, clientID, clientName string) (Task, error) {
	if clientName == "" || clientID == "" || t.ID != "" || t.Revision != 0 || t.Enabled || t.NextAt != 0 || t.ProposedBy != "" {
		return Task{}, invalid("插件只能提交新任务供用户确认")
	}
	t.ProposedBy = clientName
	return save(ctx, db, t, now, clientID)
}

func save(ctx context.Context, db *sql.DB, t Task, now time.Time, clientID string) (Task, error) {
	if err := t.normalize(now); err != nil {
		return Task{}, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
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
   AND NOT EXISTS(SELECT 1 FROM agent_automation_runs WHERE task_id=? AND status='running')`,
			t.Name, t.Prompt, t.Enabled, t.Cadence, t.LocalTime, t.LocalDate, t.Weekday, t.AccountID, t.Sender, t.Subject, t.NextAt, now.UnixMilli(), t.ID, t.Revision, t.ID)
		if err = checkChanged(result, updateErr); err != nil {
			return Task{}, err
		}
		// 条件或授权变化后，旧事件不能套用新指令。
		_, err = tx.Exec(`UPDATE agent_automation_runs SET status='interrupted',reason='changed' WHERE task_id=? AND status='queued'`, t.ID)
	}
	if err != nil {
		return Task{}, err
	}
	t.Revision++
	return t, tx.Commit()
}

func Delete(ctx context.Context, db *sql.DB, id string, revision int) error {
	return checkChanged(db.ExecContext(ctx, `DELETE FROM agent_automations WHERE id=? AND revision=? AND NOT EXISTS(
  SELECT 1 FROM agent_automation_runs WHERE task_id=? AND status='running')`, id, revision, id))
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
