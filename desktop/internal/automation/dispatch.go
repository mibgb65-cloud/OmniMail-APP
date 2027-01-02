package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/conditions"
	"omnimail/internal/groupname"
)

// Dispatch 先把已提交的业务变化转换为运行记录，再释放到期任务。
func Dispatch(ctx context.Context, db *sql.DB, now time.Time) (bool, error) {
	var ready bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM automation_events) OR EXISTS(SELECT 1 FROM automation_context c JOIN agent_automation_runs r ON r.id=c.run_id WHERE r.status='delayed' AND c.due<=?)`, now.UnixMilli()).Scan(&ready)
	if err != nil || !ready {
		return false, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`UPDATE agent_automation_runs SET status='queued' WHERE status='delayed' AND id IN (SELECT run_id FROM automation_context WHERE due<=?)`, now.UnixMilli())
	if err != nil {
		return false, err
	}
	for range 64 {
		var e Event
		var task string
		err = tx.QueryRow(`DELETE FROM automation_events WHERE id=(SELECT min(id) FROM automation_events) RETURNING id,task_id,event,object_id,account,value,previous,occurred`).Scan(&e.ID, &task, &e.Name, &e.Object, &e.Account, &e.Value, &e.Previous, &e.At)
		if err == sql.ErrNoRows {
			return true, tx.Commit()
		}
		if err != nil {
			return false, err
		}
		t, err := loadTask(tx, task)
		if err != nil {
			return false, err
		}
		if !t.Enabled || t.Workflow == nil {
			continue
		}
		if _, err = tx.Exec("SAVEPOINT incoming_event"); err != nil {
			return false, err
		}
		if err = handle(tx, t, e); err != nil {
			if _, err = tx.Exec("ROLLBACK TO incoming_event"); err != nil {
				return false, err
			}
			if _, err = tx.Exec(`INSERT INTO agent_automation_runs(task_id,trigger_key,queued_at,status,reason) VALUES(?,?,?,'failed','event')`, task, "error:"+number(e.ID), e.At); err != nil {
				return false, err
			}
		}
		if _, err = tx.Exec("RELEASE incoming_event"); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}

func handle(tx *sql.Tx, t Task, e Event) error {
	w := t.Workflow
	if w.messageEvent() {
		return mailEvent(tx, t, e)
	}
	if !w.allowsAccount(e.Account) {
		return nil
	}
	v := conditions.Values{}
	v.Set("account", e.Account)
	v.Time(time.UnixMilli(e.At))
	key := "event:" + number(e.ID)
	var refs []Reference
	switch e.Name {
	case "draft_created":
		return draftEvent(tx, t, e)
	case "sync":
		return syncEvent(tx, t, e, v)
	case "approval":
		if w.Event != "approval_"+e.Value {
			return nil
		}
		key = "approval:" + e.Object
	case "task_state":
		var trialRun bool
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM automation_activity WHERE run_id=? AND trial=1)`, e.Object).Scan(&trialRun); err != nil || trialRun {
			return err
		}
		status := e.Value
		if strings.HasPrefix(status, "waiting_") {
			status = "waiting"
		}
		if w.Target != e.Previous || t.ID == e.Previous || w.Event != "task_"+status {
			return nil
		}
		v.Set("source_task", e.Previous)
		key = "task:" + e.Object
	case "unlocked":
	case "contact_groups", "contact_created", "contact_changed", "vip", "contact_idle":
		if e.Name == "contact_groups" {
			var old, next []string
			if json.Unmarshal([]byte(e.Value), &next) != nil || json.Unmarshal([]byte(e.Previous), &old) != nil {
				return nil
			}
			// 旧任务可能保存了分组合并前的拼写。只在成员关系真正改变时触发。
			added := groupname.Index(next, w.Target) >= 0
			prior := groupname.Index(old, w.Target) >= 0
			if added == prior || added != (w.Event == "group_join") {
				return nil
			}
			e.Value, e.Previous = w.Target, ""
		}
		var name, email string
		err := tx.QueryRow(`SELECT name,email FROM contacts WHERE id=? AND is_blocked=0`, e.Object).Scan(&name, &email)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		v.Sender(name, email)
		if err = v.Contact(tx, email, false); err != nil {
			return err
		}
		refs = []Reference{{"contact", e.Object, e.Account}}
		if w.Event == "contact_idle" {
			key = "idle:" + fingerprint(e.Object, e.Value)
		}
	case "library_changed":
		key = "file:" + fingerprint(e.Object, number(e.At), e.Previous)
		v.Set("attachment_name", e.Object)
		v.Set("attachment_ext", e.Value)
		if e.Previous != "deleted" {
			refs = []Reference{{"knowledge", e.Object, ""}}
		}
	case "todo_state", "todo_created", "meeting_changed", "meeting_cancelled", "rsvp", "calendar_time":
		return calendarEvent(tx, t, e)
	default:
		return invalid("未知事件")
	}
	if e.Name == "library_changed" {
		v.Set("changed_value", e.Previous)
	} else {
		v.Set("changed_value", e.Value)
	}
	if !w.match(v) {
		return nil
	}
	return enqueue(tx, t, e, refs, key, e.At)
}

func syncEvent(tx *sql.Tx, t Task, e Event, v conditions.Values) error {
	var count int
	// 每个订阅独立记录连续失败次数，中间的 syncing 状态不会重置计数。
	err := tx.QueryRow(`SELECT stamp FROM automation_matches WHERE task_id=? AND object_id=?`, t.ID, e.Account).Scan(&count)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	recovered := e.Value == "connected"
	if recovered && count == 0 {
		return nil
	}
	count++
	if recovered {
		count = 0
	}
	_, err = tx.Exec(`INSERT OR REPLACE INTO automation_matches(task_id,object_id,stamp) VALUES (?,?,?)`, t.ID, e.Account, count)
	if err != nil {
		return err
	}
	if (t.Workflow.Event == "sync_recovered") != recovered || !recovered && count != t.Workflow.Count || !t.Workflow.match(v) {
		return nil
	}
	return enqueue(tx, t, e, nil, "sync:"+number(e.ID), e.At)
}
