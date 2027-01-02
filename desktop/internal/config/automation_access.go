package config

import "slices"

// 后台两种执行通道共用白名单。增加前台工具时必须显式决定是否允许任务调用。
var taskReads = []string{
	"list_accounts", "list_folders", "search_messages", "list_conversations", "get_conversation", "read_draft_attachment", "read_linked_mailbox",
	"list_attachments", "read_attachment", "list_knowledge_files", "read_knowledge_file", "list_business_resources", "read_business_data",
	"get_message", "get_thread", "search_contacts", "list_drafts", "get_draft", "get_outbox_status", "list_calendar_events", "get_workspace_context",
}
var taskWrites = []string{"create_draft", "update_draft", "update_messages", "set_reply_reminder", "upsert_calendar_event", "set_calendar_completed", "send_draft"}

func TaskToolAllowed(access, name string) bool {
	return (access == "read" || access == "write") && (slices.Contains(taskReads, name) || access == "write" && slices.Contains(taskWrites, name))
}

func TaskTools() map[string][]string {
	return map[string][]string{"read": taskReads, "write": taskWrites}
}
