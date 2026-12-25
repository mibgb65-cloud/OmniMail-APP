package automation

import (
	"database/sql"
	"omnimail/internal/conditions"
)

// 预览也需要事件本身依赖的字段，例如“收到多个附件”需要逐个附件的文件名。
func (w *Workflow) selectNodes() []conditions.Condition {
	nodes := w.nodes()
	add := func(field string) { nodes = append(nodes, conditions.Condition{Field: field}) }
	if w.SkipAutomatic || oneOf(w.Event, "automated", "bounce", "reply_received") {
		add("automated")
	}
	switch w.Event {
	case "invite", "conflict":
		add("invitation")
	case "attachment", "many_files":
		add("attachment_count")
	case "await_me", "repeated_sender":
		add("answered")
	case "label_add", "label_remove":
		add("label")
	case "rule_hit":
		add("rule")
	case "first_domain":
		add("recipient")
	}
	return nodes
}

func previewMatch(tx *sql.Tx, w *Workflow, m conditions.Message) (bool, error) {
	switch w.Event {
	case "received", "await_me", "still_unread", "automated", "first_sender", "attachment", "reply_received", "similar_file", "many_files", "invite", "conflict", "bounce", "contact_return", "thread_return", "participant_added":
		if m.Values.First("direction") != "in" {
			return false, nil
		}
		return mailTrigger(tx, w, Event{Name: "arrived"}, m)
	case "sent", "await_reply", "replied":
		if m.Values.First("direction") != "out" {
			return false, nil
		}
		if w.Event == "await_reply" {
			return currentMail(tx, m, w, Event{})
		}
		return mailTrigger(tx, w, Event{Name: "sent"}, m)
	case "first_domain":
		return historyTest(tx, w, m)
	case "archive":
		return m.Folder == "archive", nil
	case "read", "unread", "star", "unstar", "label_remove", "folder_leave":
		return currentMail(tx, m, w, Event{})
	case "reminder_due":
		var has bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM reply_reminders WHERE message_id=?)`, m.ID).Scan(&has)
		return has, err
	case "downloaded":
		var has bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM attachments WHERE message_id=? AND is_inline=0 AND status='ready')`, m.ID).Scan(&has)
		return has, err
	case "snooze_due":
		return m.Folder == "snoozed", nil
	}
	return true, nil
}
