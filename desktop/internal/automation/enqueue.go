package automation

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"
)

type Reference struct {
	Kind    string
	ID      string
	Account string
}

type Event struct {
	Identities                             []string `json:",omitempty"`
	Root                                   string   `json:",omitempty"`
	Stamp                                  string   `json:",omitempty"`
	ID                                     int64
	Name, Object, Account, Value, Previous string
	At                                     int64
}

func number(n int64) string { return strconv.FormatInt(n, 10) }
func fingerprint(parts ...string) string {
	data, _ := json.Marshal(parts)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func addMinutes(at int64, minutes int) int64 { return at + int64(minutes)*60000 }
func (w *Workflow) after(at int64) int64 {
	if w.Workdays == 0 {
		return addMinutes(at, w.Minutes)
	}
	d := time.UnixMilli(at)
	for left := w.Workdays; left > 0; {
		d = d.AddDate(0, 0, 1)
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			left--
		}
	}
	return d.UnixMilli()
}

func remember(tx *sql.Tx, task, key string) (bool, error) {
	r, err := tx.Exec(`INSERT INTO automation_once(task_id,identity) VALUES (?,?) ON CONFLICT DO NOTHING`, task, key)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}

// 延期运行和批量运行仍使用同一条持久化队列。只有事件标识进入上下文，触发时重新读取资料。
func enqueue(tx *sql.Tx, t Task, e Event, refs []Reference, key string, due int64) error {
	w := t.Workflow
	due = addMinutes(due, w.Delay)
	if w.Batch > 0 && len(refs) > 0 {
		if ok, err := remember(tx, t.ID, "batch:"+key); !ok || err != nil {
			return err
		}
		var id int64
		var existing string
		err := tx.QueryRow(`SELECT r.id,c.refs FROM agent_automation_runs r JOIN automation_context c ON c.run_id=r.id
   WHERE r.task_id=? AND r.status='delayed' AND c.due>? AND json_array_length(c.refs)+?<=64
   AND json_extract(c.refs,'$[0].Account')=? ORDER BY r.id DESC LIMIT 1`, t.ID, due, len(refs), refs[0].Account).Scan(&id, &existing)
		if err == nil {
			var items []Reference
			if err = json.Unmarshal([]byte(existing), &items); err != nil {
				return err
			}
			for _, ref := range refs {
				if !hasRef(items, ref) {
					items = append(items, ref)
				}
			}
			data, _ := json.Marshal(items)
			_, err = tx.Exec(`UPDATE automation_context SET refs=? WHERE run_id=?`, string(data), id)
			return err
		}
		if err != sql.ErrNoRows {
			return err
		}
		due = addMinutes(due, w.Batch)
	}
	var mailID string
	if len(refs) > 0 && refs[0].Kind == "mail" {
		mailID = refs[0].ID
	}
	status := "queued"
	if due > e.At {
		status = "delayed"
	}
	var runID int64
	err := tx.QueryRow(`INSERT INTO agent_automation_runs(task_id,trigger_key,mail_id,queued_at,status)
 VALUES (?,?,?,?,?) ON CONFLICT(task_id,trigger_key) DO NOTHING RETURNING id`, t.ID, key, mailID, e.At, status).Scan(&runID)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	data, _ := json.Marshal(refs)
	detail, _ := json.Marshal(e)
	_, err = tx.Exec(`INSERT INTO automation_context(run_id,event,due,refs,detail) VALUES (?,?,?,?,?)`, runID, w.Event, due, string(data), string(detail))
	return err
}

func hasRef(items []Reference, ref Reference) bool {
	for _, item := range items {
		if item == ref {
			return true
		}
	}
	return false
}

func loadTask(tx *sql.Tx, id string) (Task, error) {
	return scanTask(tx.QueryRow(`SELECT `+taskSelect+` FROM agent_automations WHERE id=?`, id))
}

func Record(tx *sql.Tx, event, object, account, value, previous string, now int64, topics ...string) (bool, error) {
	data, _ := json.Marshal(topics)
	res, err := tx.Exec(`INSERT INTO automation_events(task_id,event,object_id,account,value,previous,occurred)
 SELECT s.task_id,?,?,?,?,?,? FROM automation_specs s JOIN agent_automations a ON a.id=s.task_id
 WHERE a.enabled=1 AND s.event IN (SELECT value FROM json_each(?))`, event, object, account, value, previous, now, string(data))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
