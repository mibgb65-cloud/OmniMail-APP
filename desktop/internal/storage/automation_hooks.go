package storage

import (
	"fmt"
	"strings"
)

// 仅记录变化的对象标识。订阅任务在业务事务内确定，停用或改写任务时旧事件一并清理。
type workflowHook struct {
	name, table, op, when, object, account, value, previous string
	columns                                                 []string
}

func (h workflowHook) sql() string {
	names := "'" + h.name + "'"
	switch h.name {
	case "folder":
		names = "'folder_enter','folder_leave','archive','matched'"
	case "read_state":
		names = "'read','unread','matched'"
	case "star_state":
		names = "'star','unstar','matched'"
	case "label_add", "label_remove", "answer_change", "reminder_change", "reminder_removed":
		names += ",'matched'"
	case "draft_created":
		names += ",'draft_idle'"
	case "sent":
		names += ",'replied','await_reply','first_domain'"
	case "task_state":
		names = "'task_completed','task_failed','task_waiting'"
	case "approval":
		names = "'approval_approved','approval_rejected','approval_expired'"
	case "contact_groups":
		names = "'group_join','group_leave'"
	case "todo_state":
		names = "'todo_completed','todo_reopened'"
	case "sync":
		names = "'sync_error','sync_recovered'"
	}
	return fmt.Sprintf(`CREATE TRIGGER IF NOT EXISTS automation_%s AFTER %s ON %s
 WHEN (%s) AND NOT EXISTS(SELECT 1 FROM automation_quiet)
 BEGIN
 INSERT INTO automation_events(task_id,event,object_id,account,value,previous,occurred)
 SELECT s.task_id,'%s',%s,%s,%s,%s,CAST(unixepoch('subsec')*1000 AS INTEGER)
 FROM automation_specs s JOIN agent_automations t ON s.task_id=t.id WHERE t.enabled=1 AND s.event IN (%s);
 END;`, h.name, h.op, h.table, h.when, h.name, h.object, h.account, h.value, h.previous, names)
}

func workflowHooks() []workflowHook {
	var list []workflowHook
	add := func(name, table, columns, op, when, object, account, value, previous string) {
		list = append(list, workflowHook{name, table, op, when, object, account, value, previous, strings.Fields(columns)})
	}
	const blank = "''"
	const visible = "NEW.folder NOT IN ('drafts','scheduled','outbox','trash','spam')"
	for _, attr := range []struct{ name, col string }{{"folder", "folder"}, {"read_state", "is_unread"}, {"star_state", "is_starred"}} {
		col := attr.col
		add(attr.name, "messages", "id account_id folder "+col, "UPDATE OF "+col, visible+" AND OLD."+col+"<>NEW."+col, "NEW.id", "NEW.account_id", "NEW."+col, "OLD."+col)
	}
	add("snooze_due", "messages", "id account_id folder snooze_until", "UPDATE OF folder", "OLD.folder='snoozed' AND NEW.folder='inbox' AND OLD.snooze_until>0 AND OLD.snooze_until<=unixepoch('subsec')*1000", "NEW.id", "NEW.account_id", "NEW.folder", "OLD.folder")
	add("label_add", "message_labels", "message_id label_id", "INSERT", "1", "NEW.message_id", blank, "NEW.label_id", blank)
	add("label_remove", "message_labels", "message_id label_id", "DELETE", "1", "OLD.message_id", blank, "OLD.label_id", blank)
	add("answer_change", "answered_messages", "message_id", "INSERT", "1", "NEW.message_id", blank, blank, blank)
	add("reminder_change", "reply_reminders", "message_id", "INSERT", "1", "NEW.message_id", blank, blank, blank)
	add("reminder_removed", "reply_reminders", "message_id", "DELETE", "1", "OLD.message_id", blank, blank, blank)
	add("downloaded", "attachments", "id message_id status is_inline blob_sha256", "UPDATE OF status,blob_sha256", "NEW.is_inline=0 AND NEW.status='ready' AND (OLD.status<>'ready' OR OLD.blob_sha256<>NEW.blob_sha256)", "NEW.message_id", blank, "NEW.id", blank)
	add("draft_created", "drafts", "id account_id mode", "INSERT", "1", "NEW.id", "NEW.account_id", "NEW.mode", blank)
	const outbox = "id state account_id message_id draft_id"
	add("scheduled", "outbox_jobs", outbox, "INSERT", "NEW.state='scheduled'", "NEW.message_id", "NEW.account_id", "NEW.id", blank)
	add("sent", "outbox_jobs", outbox, "UPDATE OF state", "NEW.state='sent' AND OLD.state<>'sent'", "NEW.message_id", "NEW.account_id", "NEW.id", "coalesce((SELECT mode FROM drafts WHERE id=NEW.draft_id),'')")
	add("send_failed", "outbox_jobs", outbox, "UPDATE OF state", "NEW.state='failed' AND OLD.state<>'failed'", "NEW.message_id", "NEW.account_id", "NEW.id", blank)
	const calendar = "uid account_id source method message_id completed_at"
	add("todo_created", "calendar_events", calendar, "INSERT", "NEW.method='PUBLISH'", "NEW.uid", "NEW.account_id", blank, blank)
	add("todo_state", "calendar_events", calendar, "UPDATE OF completed_at", "(NEW.completed_at>0)<>(OLD.completed_at>0)", "NEW.uid", "NEW.account_id", "NEW.completed_at", blank)
	add("meeting_changed", "calendar_events", calendar+" start_at end_at sequence title location", "UPDATE", "NEW.method NOT IN ('CANCEL','PUBLISH') AND (NEW.start_at<>OLD.start_at OR NEW.end_at<>OLD.end_at OR NEW.sequence<>OLD.sequence OR NEW.title<>OLD.title OR NEW.location<>OLD.location)", "NEW.uid", "NEW.account_id", blank, blank)
	add("meeting_cancelled", "calendar_events", calendar, "UPDATE OF method", "NEW.method='CANCEL' AND OLD.method<>'CANCEL'", "NEW.uid", "NEW.account_id", blank, blank)
	add("rsvp", "calendar_events", calendar+" attendees_json rsvp_status", "UPDATE OF attendees_json,rsvp_status", "NEW.method<>'CANCEL' AND (NEW.rsvp_status<>OLD.rsvp_status OR NEW.attendees_json<>OLD.attendees_json)", "NEW.uid", "NEW.account_id", "NEW.rsvp_status", blank)
	const contacts = "id source_account_id user_edited groups_json is_vip is_blocked"
	add("contact_created", "contacts", contacts, "INSERT", "NEW.is_blocked=0", "NEW.id", "NEW.source_account_id", blank, blank)
	add("contact_groups", "contacts", contacts, "UPDATE OF groups_json", "OLD.groups_json<>NEW.groups_json", "NEW.id", "NEW.source_account_id", "NEW.groups_json", "OLD.groups_json")
	add("vip", "contacts", contacts, "UPDATE OF is_vip", "NEW.is_vip=1 AND OLD.is_vip=0", "NEW.id", "NEW.source_account_id", blank, blank)
	add("contact_changed", "contacts", contacts+" email name company title phone note", "UPDATE", "NEW.user_edited=1 AND (OLD.email<>NEW.email OR OLD.name<>NEW.name OR OLD.company<>NEW.company OR OLD.title<>NEW.title OR OLD.phone<>NEW.phone OR OLD.note<>NEW.note)", "NEW.id", "NEW.source_account_id", blank, blank)
	add("task_state", "agent_automation_runs", "id status task_id", "UPDATE OF status", "NEW.status<>OLD.status AND NEW.status IN ('completed','failed','waiting_permission','waiting_input')", "NEW.id", blank, "NEW.status", "NEW.task_id")
	add("approval", "mcp_send_approvals", "id account_id state", "UPDATE OF state", "NEW.state<>OLD.state AND NEW.state IN ('approved','rejected','expired')", "NEW.id", "NEW.account_id", "NEW.state", blank)
	add("sync", "accounts", "id status", "UPDATE OF status", "NEW.status IN ('error','auth-expired','connected','disconnected')", "NEW.id", "NEW.id", "NEW.status", "OLD.status")
	return list
}
