package automation

import (
	"database/sql"
	"encoding/json"
	"slices"
	"time"

	"omnimail/internal/conditions"
	"omnimail/internal/groupname"
)

// 延迟、休眠、等待模型确认后都重新检查对象。批量任务逐封剔除已经失效的邮件。
func (j *Job) refresh(tx *sql.Tx, taskID string, now time.Time, kb string) (bool, error) {
	w := j.Workflow
	var raw, detail string
	if err := tx.QueryRow(`SELECT refs,detail FROM automation_context WHERE run_id=?`, j.ID).Scan(&raw, &detail); err != nil {
		return false, err
	}
	var refs []Reference
	if err := json.Unmarshal([]byte(raw), &refs); err != nil {
		return false, err
	}
	if err := json.Unmarshal([]byte(detail), &j.Event); err != nil {
		return false, err
	}
	if w.Event == "library_changed" && !j.Event.currentFile(kb) {
		return false, nil
	}
	if w.Event == "external" {
		var ids []string
		for _, ref := range refs {
			ids = append(ids, ref.ID)
		}
		if err := externalAccess(tx, w.Target, ids); err != nil {
			return false, nil
		}
	}
	j.MailID = ""
	j.AccountID = j.Event.Account
	var used []string
	for pos, ref := range refs {
		if !w.allowsAccount(ref.Account) {
			continue
		}
		ok, err := j.available(tx, ref, now)
		if err == sql.ErrNoRows || err == nil && !ok {
			continue
		}
		if err != nil {
			return false, err
		}
		if ref.Kind == "mail" && j.MailID == "" {
			j.MailID = ref.ID
		}
		if len(j.Refs) == 0 {
			j.AccountID = ref.Account
		}
		j.Refs = append(j.Refs, ref)
		if pos < len(j.Event.Identities) {
			used = append(used, j.Event.Identities[pos])
		}
	}
	if len(refs) > 0 && len(j.Refs) == 0 || w.messageEvent() && j.MailID == "" {
		return false, nil
	}
	if w.Event == "downloaded" && len(j.Refs) != 2 {
		return false, nil
	}
	if oneOf(w.Event, "thread_burst", "repeated_sender") && len(j.Refs) < w.Count {
		return false, nil
	}
	if w.Event == "threshold" && j.TurnID == "" && len(j.Refs) < w.Count {
		ok, err := j.thresholdReached(tx, taskID, now.UnixMilli())
		if !ok || err != nil {
			return false, err
		}
	}
	if j.TurnID == "" && len(used) > 0 {
		if err := markUsed(tx, taskID, used); err != nil {
			return false, err
		}
	}
	if len(refs) != len(j.Refs) {
		data, _ := json.Marshal(j.Refs)
		if _, err := tx.Exec(`UPDATE automation_context SET refs=? WHERE run_id=?`, string(data), j.ID); err != nil {
			return false, err
		}
		if _, err := tx.Exec(`UPDATE agent_automation_runs SET mail_id=? WHERE id=?`, j.MailID, j.ID); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (j *Job) available(tx *sql.Tx, ref Reference, now time.Time) (bool, error) {
	w, e := j.Workflow, j.Event
	switch ref.Kind {
	case "mail":
		if ok, err := w.inView(tx, ref.ID); !ok || err != nil {
			return false, err
		}
		m, err := conditions.Load(tx, ref.ID, w.selectNodes())
		if err != nil {
			return false, err
		}
		if m.Account != ref.Account || oneOf(m.Folder, "trash", "spam", "drafts") || oneOf(m.Folder, "outbox", "scheduled") && !oneOf(w.Event, "scheduled", "send_failed") {
			return false, nil
		}
		if err = messageFacts(tx, &m, w, now.UnixMilli()); err != nil {
			return false, err
		}
		m.Values.Set("changed_value", e.Value)
		if w.Event == "folder_leave" {
			m.Values.Set("changed_value", e.Previous)
		}
		if !w.match(m.Values) {
			return false, nil
		}
		return currentMail(tx, m, w, e)
	case "attachment":
		var ok bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM attachments WHERE id=? AND message_id=? AND status='ready')`, ref.ID, j.MailID).Scan(&ok)
		return ok, err
	case "draft":
		v, stamp, err := draftValues(tx, ref.ID, w)
		if err != nil {
			return false, err
		}
		var pending bool
		err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM outbox_jobs WHERE draft_id=? AND state<>'canceled')`, ref.ID).Scan(&pending)
		return !pending && v.First("account") == ref.Account && (w.Event != "draft_idle" || number(stamp) == e.Previous) && w.match(v), err
	case "calendar":
		return currentCalendar(tx, w, ref, e, now)
	case "contact":
		var name, email string
		var last int64
		err := tx.QueryRow(`SELECT name,email,last_contact_at FROM contacts WHERE id=? AND source_account_id=? AND is_blocked=0`, ref.ID, ref.Account).Scan(&name, &email, &last)
		if err != nil || w.Event == "contact_idle" && number(last) != e.Value {
			return false, err
		}
		v := conditions.Values{}
		v.Sender(name, email)
		v.Set("account", ref.Account)
		v.Set("changed_value", e.Value)
		v.Time(time.UnixMilli(e.At))
		if err = v.Contact(tx, email, false); err != nil {
			return false, err
		}
		if w.Event == "vip" && v.First("vip") != "true" {
			return false, nil
		}
		if oneOf(w.Event, "group_join", "group_leave") {
			member := groupname.Index(v["contact_group"], w.Target) >= 0
			if member != (w.Event == "group_join") {
				return false, nil
			}
		}
		return w.match(v), nil
	case "knowledge":
		return true, nil
	}
	return false, nil
}

func currentMail(tx *sql.Tx, m conditions.Message, w *Workflow, e Event) (bool, error) {
	v := m.Values
	switch w.Event {
	case "archive":
		return m.Folder == "archive", nil
	case "rule_hit":
		var active bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM inbox_rules WHERE id=? AND enabled=1 AND account_scope IN ('all',?))`, w.Target, m.Account).Scan(&active)
		return active && slices.Contains(v["rule"], w.Target), err
	case "await_reply":
		answered, err := peerAnswered(tx, m)
		return !answered, err
	case "await_me", "repeated_sender":
		return v.First("answered") == "false", nil
	case "still_unread", "unread", "read":
		return (v.First("unread") == "true") == (w.Event != "read"), nil
	case "star", "unstar":
		return (v.First("starred") == "true") == (w.Event == "star"), nil
	case "folder_enter", "folder_leave":
		return (m.Folder == w.Target) == (w.Event == "folder_enter"), nil
	case "label_add", "label_remove":
		return slices.Contains(v["label"], w.Target) == (w.Event == "label_add"), nil
	case "reminder_due":
		var due int64
		err := tx.QueryRow(`SELECT due_at FROM reply_reminders WHERE message_id=?`, m.ID).Scan(&due)
		return number(due) == e.Value, err
	case "scheduled", "send_failed":
		var state string
		err := tx.QueryRow(`SELECT state FROM outbox_jobs WHERE message_id=? AND id=?`, m.ID, e.Value).Scan(&state)
		return state == "scheduled" && w.Event == "scheduled" || state == "failed" && w.Event == "send_failed", err
	}
	return true, nil
}
