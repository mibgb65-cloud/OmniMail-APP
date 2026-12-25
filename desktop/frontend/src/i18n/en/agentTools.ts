import type { agentTools as zhAgentTools } from "../zh/agentTools.ts";

export const agentTools = {
  read_automations: "Read automation settings",
  read_automationsDetail:
    "Look up triggers, tasks, inbox rules, labels, folders and other options.",
  configure_automation: "Create or edit an automation",
  configure_automationDetail:
    "Set up triggers, filters and actions for review in Automations.",
  run_automation: "Run linked automations",
  run_automationDetail:
    "Run tasks linked to this client on mail from authorized accounts.",
  propose_automation: "Propose an automation",
  propose_automationDetail:
    "Prepare a schedule or mail trigger for review in OmniMail.",
  files: "Attachments & Reference Library",
  business: "Business data",
  rulesAndSettings: "Rules & business settings",
  conversations: "Conversations",
  get_message: "Read complete message",
  get_messageDetail:
    "Read plain text or sanitized HTML, headers, participants, labels, invitations and IDs for attachments and inline images.",
  list_attachments: "Find attachments",
  list_attachmentsDetail:
    "Find files and inline images by message, account, or filename.",
  read_attachment: "Read attachment content",
  read_attachmentDetail:
    "Download and parse documents and inline images. Read extracted content or the original file in chunks.",
  read_draft_attachment: "Read draft attachment",
  read_draft_attachmentDetail: "Read a file already attached to a draft.",
  list_knowledge_files: "Browse the Reference Library",
  list_knowledge_filesDetail:
    "Browse files and subfolders in the local folder and filter by filename.",
  read_knowledge_file: "Read a Reference Library file",
  read_knowledge_fileDetail:
    "Read documents and images in the local folder, including long files in sections.",
  list_business_resources: "Browse business resources",
  list_business_resourcesDetail:
    "See the available business datasets in this workspace.",
  read_business_data: "Read business data",
  read_business_dataDetail:
    "Query contacts, events, todos, rules, labels, and business status.",
  read_linked_mailbox: "Read connected mailbox",
  read_linked_mailboxDetail:
    "Read connected WorkBuddy mail and Muse conversations.",
  list_conversations: "Find conversations",
  list_conversationsDetail:
    "Find personal, group, and notification conversations.",
  get_conversation: "Read conversation history",
  get_conversationDetail:
    "Read historical messages, participants, and shared files.",
  connect: "Connecting to {engine}",
  probe: "Checking sign-in and available models",
  load: "Loading your conversations",
  success: "{engine} is ready",
  restored: "Previous chat restored",
  connectFailed: "Could not connect to {engine}",
  historyFailed: "Could not load conversations",
  retry: "Reconnect",
  sessionRetry: "Reload",
  start: "Starting a Codex conversation",
  resume: "Resuming your Codex conversation",
  skill: "Loading the selected skill",
  tools: "Preparing tools for this turn",
  label: "MCP",
  toolTitle: "MCP tools",
  available: "On demand",
  connected: "Connected this turn",
  checking: "Connecting",
  notConnected: "Offline",
  auth: "Sign in required",
  disabled: "Disabled",
  configured: "Configured",
  search: "Search tools or servers",
  none: "No matching tools",
  empty: "No tools returned by this server",
  loadTools: "Loading tools",
  failedTools: "Could not load tools",
  serverFailed: "Could not load other Codex servers",
  retryTools: "Retry",
  toolsCount: "{count} tools",
  read: "Read only",
  local: "Local action",
  approval: "Approval required",
  mail: "Mail & contacts",
  drafts: "Drafts",
  outbox: "Sending & delivery",
  calendar: "Calendar",
  workspace: "Workspace",
  other: "Other",
  back: "Back to tools",
  toolAction: "Add to prompt",
  useTitle: "Use {name} ",
  limit: "Not enough space in the prompt",
  servers: "From Codex",
  settings: "MCP & API settings",
  oneTool: "1 tool",
  serverPending: "Waiting for tools to be ready",
  list_accounts: "List accounts",
  list_accountsDetail:
    "List authorized accounts, providers, sending modes and current sending capabilities.",
  list_folders: "List folders",
  list_foldersDetail:
    "View total and unread counts per folder. Select one account to see label counts as well.",
  search_messages: "Search mail",
  search_messagesDetail: "Find mail by keyword, folder or read status.",
  get_thread: "Read a thread",
  get_threadDetail: "Read messages and context in an email thread.",
  search_contacts: "Find contacts",
  search_contactsDetail: "Find people by name or email address.",
  list_drafts: "List drafts",
  list_draftsDetail: "List available local email drafts.",
  get_draft: "Read a draft",
  get_draftDetail: "View the content and recipients of a draft.",
  create_draft: "Create a draft",
  create_draftDetail:
    "Save a new local draft. Reply, reply all and forward require body access to quote the original. Add local files in the composer.",
  update_draft: "Edit a draft",
  update_draftDetail:
    "Edit the sending account, recipients, Cc, Bcc, subject and body.",
  ui_open_compose_prefill: "Draft and open composer",
  ui_open_compose_prefillDetail:
    "Prepare an email or invitation and open it for review.",
  open_draft_in_app: "Open a draft",
  open_draft_in_appDetail: "Open an existing draft in the composer.",
  delete_draft: "Delete a draft",
  delete_draftDetail: "Remove a specific draft from the local drafts folder.",
  list_calendar_events: "Check calendar",
  list_calendar_eventsDetail:
    "Read events, attendees, meeting links and conflicts for a time range.",
  upsert_calendar_event: "Add or edit an event",
  upsert_calendar_eventDetail:
    "Create or update an event on your local calendar.",
  set_calendar_completed: "Mark to-do complete",
  set_calendar_completedDetail:
    "Mark a local calendar event or to-do as completed or incomplete.",
  update_messages: "Organize messages",
  update_messagesDetail:
    "Mark read/unread, star, move/archive, label, or snooze authorized messages (no permanent delete).",
  set_reply_reminder: "Set reply reminder",
  set_reply_reminderDetail:
    "Set a 1–365 day follow-up reminder on a received email, or 0 to clear it.",
  upsert_inbox_rule: "Create or edit inbox rule",
  upsert_inbox_ruleDetail:
    "Preview with dryRun or save an inbox classification rule.",
  upsert_label: "Create or edit label",
  upsert_labelDetail: "Create or update a workspace label name and color.",
  upsert_contact: "Create or edit contact",
  upsert_contactDetail: "Save contact details, notes, groups, and VIP status.",
  configure_auto_reply: "Configure vacation reply",
  configure_auto_replyDetail:
    "Enable or update vacation auto-reply schedule, scope, subject, and body.",
  configure_smart_filing: "Configure smart filing",
  configure_smart_filingDetail:
    "Preview or toggle incoming/outgoing smart folder filing for an IMAP account.",
  update_business_preferences: "Update business preferences",
  update_business_preferencesDetail:
    "Update safe workspace preferences like default sender, undo delay, sync interval, and personal memory.",
  send_draft: "Request to send",
  send_draftDetail: "Submit a draft for your approval before delivery.",
  get_outbox_status: "Check delivery",
  get_outbox_statusDetail:
    "Check this client’s requests or delivery status for authorized accounts.",
  cancel_outbox_job: "Cancel a send",
  cancel_outbox_jobDetail:
    "Withdraw this client’s pending request or cancel an authorized account’s delivery during the undo window.",
  get_workspace_context: "Read workspace context",
  get_workspace_contextDetail:
    "Read the current view, selected message, conversation or calendar date.",
  ui_navigate: "Navigate in OmniMail",
  ui_navigateDetail: "Open a message, contact, conversation or calendar date.",
  ui_highlight_messages: "Highlight mail",
  ui_highlight_messagesDetail: "Highlight messages in the mail list.",
} satisfies typeof zhAgentTools;
