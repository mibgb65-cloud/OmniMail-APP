package mcpserver

import (
	"encoding/json"
	"omnimail/internal/config"
)

type toolRoute struct {
	internalOnly bool
	scope        string
	extraScope   string
	fn           func(*GuardContext, json.RawMessage) (toolOutcome, error)
}

func (m *Manager) toolRoutes() map[string]toolRoute {
	return map[string]toolRoute{
		"run_automation":              {scope: ScopeRunAutomation, fn: m.toolRunAutomation},
		"read_automations":            {internalOnly: true, scope: ScopeProposeAutomation, fn: m.toolReadAutomations},
		"configure_automation":        {internalOnly: true, scope: ScopeProposeAutomation, fn: m.toolConfigureAutomation},
		"propose_automation":          {scope: ScopeProposeAutomation, fn: m.toolProposeAutomation},
		"list_accounts":               {scope: ScopeReadMeta, fn: m.toolListAccounts},
		"list_folders":                {scope: ScopeReadFolders, fn: m.toolListFolders},
		"search_messages":             {scope: ScopeReadMeta, fn: m.toolSearchMessages},
		"list_conversations":          {scope: ScopeReadBusiness, internalOnly: true, fn: m.toolListConversations},
		"get_conversation":            {scope: ScopeReadBusiness, internalOnly: true, fn: m.toolGetConversation},
		"read_draft_attachment":       {scope: ScopeReadBusiness, internalOnly: true, fn: m.toolReadDraftAttachment},
		"read_linked_mailbox":         {scope: ScopeReadBusiness, internalOnly: true, fn: m.toolReadLinkedMailbox},
		"list_attachments":            {scope: ScopeReadAttachments, extraScope: ScopeReadBody, fn: m.toolListAttachments},
		"read_attachment":             {scope: ScopeReadAttachments, extraScope: ScopeReadBody, fn: m.toolReadAttachment},
		"list_knowledge_files":        {scope: ScopeReadKnowledge, fn: m.toolListKnowledgeFiles},
		"read_knowledge_file":         {scope: ScopeReadKnowledge, fn: m.toolReadKnowledgeFile},
		"list_business_resources":     {scope: ScopeReadBusiness, fn: m.toolListBusinessResources},
		"read_business_data":          {scope: ScopeReadBusiness, fn: m.toolReadBusinessData},
		"get_message":                 {scope: ScopeReadBody, internalOnly: true, fn: m.toolGetMessage},
		"get_thread":                  {scope: ScopeReadBody, fn: m.toolGetThread},
		"search_contacts":             {scope: ScopeReadContacts, fn: m.toolSearchContacts},
		"create_draft":                {scope: ScopeWriteDraft, fn: m.toolCreateDraft},
		"update_draft":                {scope: ScopeWriteDraft, fn: m.toolUpdateDraft},
		"list_drafts":                 {scope: ScopeWriteDraft, fn: m.toolListDrafts},
		"get_draft":                   {scope: ScopeWriteDraft, fn: m.toolGetDraft},
		"delete_draft":                {scope: ScopeWriteDraft, fn: m.toolDeleteDraft},
		"open_draft_in_app":           {scope: ScopeWriteDraft, fn: m.toolOpenDraftInApp},
		"send_draft":                  {scope: ScopeSendMail, fn: m.toolSendDraft},
		"get_outbox_status":           {scope: ScopeSendMail, fn: m.toolGetOutboxStatus},
		"cancel_outbox_job":           {scope: ScopeSendMail, fn: m.toolCancelOutboxJob},
		"get_workspace_context":       {scope: ScopeUIControl, fn: m.toolGetWorkspaceContext},
		"ui_navigate":                 {scope: ScopeUIControl, fn: m.toolUINavigate},
		"ui_open_compose_prefill":     {scope: ScopeUIControl, extraScope: ScopeWriteDraft, fn: m.toolUIOpenComposePrefill},
		"ui_highlight_messages":       {scope: ScopeUIControl, fn: m.toolUIHighlightMessages},
		"list_calendar_events":        {scope: ScopeReadCalendar, fn: m.toolListCalendarEvents},
		"upsert_calendar_event":       {scope: ScopeWriteCalendar, fn: m.toolUpsertCalendarEvent},
		"set_calendar_completed":      {scope: ScopeWriteCalendar, fn: m.toolSetCalendarCompleted},
		"update_messages":             {scope: ScopeManageMail, fn: m.toolUpdateMessages},
		"set_reply_reminder":          {scope: ScopeManageMail, fn: m.toolSetReplyReminder},
		"upsert_inbox_rule":           {scope: ScopeManageSettings, fn: m.toolUpsertInboxRule},
		"upsert_label":                {scope: ScopeManageSettings, fn: m.toolUpsertLabel},
		"upsert_contact":              {scope: ScopeManageSettings, fn: m.toolUpsertContact},
		"configure_auto_reply":        {scope: ScopeManageSettings, fn: m.toolConfigureAutoReply},
		"configure_smart_filing":      {scope: ScopeManageSettings, fn: m.toolConfigureSmartFiling},
		"update_business_preferences": {scope: ScopeManageSettings, fn: m.toolUpdateBusinessPreferences},
	}
}

func canCallTool(client ClientKeyDTO, scope string) bool {
	return clientHasScope(client, scope) &&
		((scope != ScopeReadContacts && scope != ScopeReadBusiness && scope != ScopeReadKnowledge && scope != ScopeManageSettings) || client.AllAccounts) &&
		(scope != ScopeSendMail || client.SendPolicy != SendPolicyDisabled)
}

func canCallRoute(client ClientKeyDTO, r toolRoute) bool {
	return (!r.internalOnly || client.internalAgent) && canCallTool(client, r.scope) && (r.extraScope == "" || canCallTool(client, r.extraScope))
}

// 后台执行保留读取、邮件整理、待办标记、草稿和审批入口，避免抢占工作台、撤销已有操作或修改全局业务设置。
func blockedInBackground(client ClientKeyDTO, name string) bool {
	if client.automated && client.taskAccess != "" {
		return !config.TaskToolAllowed(client.taskAccess, name)
	}
	switch name {
	case "ui_navigate", "ui_open_compose_prefill", "ui_highlight_messages", "open_draft_in_app",
		"delete_draft", "cancel_outbox_job", "propose_automation", "run_automation",
		"read_automations", "configure_automation",
		"upsert_inbox_rule", "upsert_label", "upsert_contact", "configure_auto_reply",
		"configure_smart_filing", "update_business_preferences":
		return client.automated
	}
	return false
}
