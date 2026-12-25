package automation

import (
	"database/sql"
	"omnimail/internal/conditions"
	"strings"
)

var incomingEvents = []string{"received", "matched", "folder_enter", "folder_leave", "archive", "first_sender", "automated", "bounce",
	"reply_received", "await_me", "still_unread", "thread_return", "thread_burst", "repeated_sender", "participant_added", "attachment", "many_files", "similar_file",
	"invite", "conflict", "first_domain", "contact_return"}

func Ingest(tx *sql.Tx, account, id, rfc, sender, subject, original, final string, now int64) (bool, error) {
	if oneOf(final, "trash", "spam", "drafts", "outbox", "scheduled") {
		return false, nil
	}
	if original == "sent" {
		return Record(tx, "sent", id, account, "", "", now, "sent", "replied", "await_reply", "first_domain", "folder_enter")
	}
	if original != "inbox" {
		return Record(tx, "arrived", id, account, final, original, now, "folder_enter", "matched")
	}
	legacy, err := EnqueueMail(tx, account, id, rfc, sender, subject, now)
	if err != nil {
		return false, err
	}
	queued, err := Record(tx, "arrived", id, account, final, original, now, incomingEvents...)
	if err != nil {
		return false, err
	}
	// 快速标星、已读或手动整理可能早于后台派发。只为入库事务中已满足的订阅记录初始状态。
	res, err := tx.Exec(`INSERT INTO automation_events(task_id,event,object_id,account,value,previous,occurred)
 SELECT s.task_id,'arrived',?1,?2,?3,?4,?5 FROM automation_specs s JOIN agent_automations a ON a.id=s.task_id
 WHERE a.enabled=1 AND s.event IN ('star','read','rule_hit') AND CASE s.event
 WHEN 'star' THEN (SELECT is_starred FROM messages WHERE id=?1)
 WHEN 'read' THEN (SELECT is_unread=0 FROM messages WHERE id=?1)
 WHEN 'rule_hit' THEN EXISTS(SELECT 1 FROM automation_rule_hits WHERE message_id=?1 AND rule_id=json_extract(s.spec,'$.target')) END`, id, account, final, original, now)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return legacy || queued || n > 0, err
}

func mailIdentity(m conditions.Message) string {
	if m.RFC != "" {
		return "rfc:" + fingerprint(m.Account, strings.Trim(m.RFC, "<>"))
	}
	return "mail:" + m.ID
}

func mailEvent(tx *sql.Tx, t Task, e Event) error {
	w := t.Workflow
	m, err := conditions.Load(tx, e.Object, w.selectNodes())
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if oneOf(m.Folder, "spam", "trash", "drafts") || !w.allowsAccount(m.Account) {
		return nil
	}
	if ok, err := w.inView(tx, e.Object); err != nil || !ok {
		return err
	}
	v := m.Values
	if err := messageFacts(tx, &m, w, e.At); err != nil {
		return err
	}
	if e.Name == "folder" && w.Event == "folder_leave" {
		v.Set("changed_value", e.Previous)
	} else {
		v.Set("changed_value", e.Value)
	}
	if w.Event == "matched" {
		return transition(tx, t, e, m)
	}
	if !w.match(v) {
		return nil
	}
	ok, err := mailTrigger(tx, w, e, m)
	if !ok || err != nil {
		return err
	}
	due := e.At
	if oneOf(w.Event, "await_me", "still_unread", "await_reply") {
		at := m.Received
		if at <= 0 || at > e.At {
			at = e.At
		}
		due = max(due, w.after(at))
	}
	key := "event:" + number(e.ID)
	if e.Name == "reminder_due" {
		key = "reminder:" + m.ID + ":" + e.Value
	}
	if e.Name == "arrived" || e.Name == "sent" || w.OncePerMail {
		key = mailIdentity(m)
	}
	if w.Event == "thread_burst" || w.Event == "repeated_sender" {
		return cluster(tx, t, e, m)
	}
	refs := []Reference{{"mail", m.ID, m.Account}}
	if w.Event == "downloaded" {
		refs = append(refs, Reference{"attachment", e.Value, m.Account})
	}
	return enqueue(tx, t, e, refs, key, due)
}

func mailTrigger(tx *sql.Tx, w *Workflow, e Event, m conditions.Message) (bool, error) {
	v := m.Values
	switch w.Event {
	case "rule_hit":
		if e.Name == "rule_hit" && e.Value != w.Target {
			return false, nil
		}
		return currentMail(tx, m, w, e)
	case "folder_enter":
		return (e.Value == w.Target || e.Name == "sent" && m.Folder == w.Target), nil
	case "folder_leave":
		return e.Previous == w.Target && e.Previous != e.Value, nil
	case "label_add", "label_remove":
		return e.Value == w.Target, nil
	case "star":
		return e.Name == "arrived" && v.First("starred") == "true" || e.Value == "1", nil
	case "unstar":
		return e.Value == "0", nil
	case "read":
		return e.Name == "arrived" && v.First("unread") == "false" || e.Value == "0", nil
	case "unread":
		return e.Value == "1", nil
	case "archive":
		return e.Value == "archive", nil
	case "snooze_due":
		return e.Previous == "snoozed" && e.Value == "inbox", nil
	case "first_sender":
		return v.First("first_contact") == "true", nil
	case "automated":
		return v.First("automated") == "true", nil
	case "replied":
		return oneOf(e.Previous, "reply", "reply-all") || v.First("reply") == "true", nil
	case "bounce":
		return isBounce(m), nil
	case "still_unread":
		return v.First("unread") == "true", nil
	case "await_me":
		return v.First("answered") == "false", nil
	case "reply_received":
		return replyToUs(tx, m)
	case "first_domain", "contact_return", "thread_return", "participant_added":
		return historyTest(tx, w, m)
	case "many_files":
		return len(v["attachment_name"]) >= 2, nil
	case "similar_file":
		return similarFile(tx, w, m)
	case "attachment":
		return v.First("has_attachment") == "true", nil
	case "invite":
		return v.First("invitation") == "true" && v.First("method") == "REQUEST", nil
	case "conflict":
		return v.First("conflict") == "true", nil
	}
	return true, nil
}
