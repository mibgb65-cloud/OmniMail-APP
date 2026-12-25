package automation

import (
	"database/sql"
	"strings"

	"omnimail/internal/conditions"
	"omnimail/internal/mailfolders"
)

func (w *Workflow) accountEvent() bool {
	return w.messageEvent() || oneOf(eventTypes[w.Event].group, "contacts", "send", "calendar") || strings.HasPrefix(w.Event, "sync_") || strings.HasPrefix(w.Event, "approval_")
}

func (w *Workflow) allowsField(field string) bool {
	if oneOf(field, "hour", "weekday", "when") {
		return w.Event != "schedule" || w.FilterMail
	}
	if field == "account" {
		return w.accountEvent()
	}
	if w.messageEvent() {
		return !oneOf(field, "changed_value", "draft_mode", "source_task", "title", "completed")
	}
	if w.Event == "library_changed" {
		return oneOf(field, "attachment_name", "attachment_ext", "changed_value")
	}
	switch eventTypes[w.Event].group {
	case "contacts":
		return oneOf(field, "sender_email", "sender_domain", "sender", "from", "contact", "company", "contact_group", "vip")
	case "calendar":
		return oneOf(field, "title", "organizer", "attendee", "participant_count", "rsvp", "completed")
	case "send":
		return oneOf(field, "recipient", "to", "cc", "bcc", "recipient_group", "participant_count", "subject", "body", "language", "reply", "forward", "invitation", "has_attachment", "attachment_name", "attachment_ext", "attachment_count", "attachment_size", "draft_mode")
	}
	return false
}

func (w *Workflow) validateFields(nodes []conditions.Condition) error {
	for _, node := range nodes {
		if node.Field != "" && !w.allowsField(node.Field) {
			return invalid("匹配条件不适用于所选事件")
		}
		if err := w.validateFields(node.Children); err != nil {
			return err
		}
	}
	return nil
}

func (w *Workflow) validateOptions() error {
	if w.FilterMail && w.Event != "schedule" || len(w.Accounts) > 0 && !w.accountEvent() {
		return invalid("此事件不支持指定的邮箱筛选")
	}
	if (w.SkipAutomatic || w.OncePerMail) && !w.messageEvent() || w.Event == "automated" && w.SkipAutomatic {
		return invalid("邮件筛选与触发事件冲突")
	}
	if w.Event == "similar_file" {
		if !oneOf(w.Target, "", "type", "name") {
			return invalid("请选择附件比对方式")
		}
	} else if !w.needsTarget() && w.Target != "" {
		return invalid("此事件不需要关联对象")
	}
	if w.timed() != (w.Minutes > 0 || w.Workdays > 0) || w.Minutes > 0 && w.Workdays > 0 {
		return invalid("请选择一种有效的等待时长")
	}
	if oneOf(w.Event, "threshold", "thread_burst", "repeated_sender", "sync_error") != (w.Count > 0) {
		return invalid("请检查事件的触发数量")
	}
	if w.Batch > 0 && (!w.messageEvent() || oneOf(w.Event, "scheduled", "send_failed", "downloaded", "reminder_due", "thread_burst", "repeated_sender", "manual", "external", "threshold", "schedule")) {
		return invalid("该事件不支持按时间合并")
	}
	if w.Semantic != "" && (!valid(w.Semantic, 500) || strings.TrimSpace(w.Semantic) == "" || !w.messageEvent() || w.Batch > 0 || w.FilterMail || oneOf(w.Event, "repeated_sender", "thread_burst", "threshold", "scheduled", "send_failed")) {
		return invalid("语义筛选仅适用于逐封处理的邮件，请填写有效的筛选要求")
	}
	return nil
}

func (w *Workflow) checkFolder(tx *sql.Tx) error {
	if !oneOf(w.Event, "folder_enter", "folder_leave") || oneOf(w.Target, "inbox", "archive", "sent", "snoozed") {
		return nil
	}
	var account string
	if err := tx.QueryRow(`SELECT account_id FROM remote_mailboxes WHERE local_folder=?`, w.Target).Scan(&account); err != nil || !w.allowsAccount(account) {
		return invalid("请选择邮箱范围内的文件夹")
	}
	return mailfolders.CheckTarget(tx, account, w.Target)
}
