import type { McpServerInfo } from "../../bindings/omnimail/internal/agentharness/models";
import type { AgentToolInfo } from "../../bindings/omnimail/internal/mcpserver/models";
import {
  ListCodexMcpServers,
  ListMailMcpTools,
} from "../../bindings/omnimail/services/agentservice";
import { isWailsDesktop } from "../state/storageHelpers";
import { mockMailTools } from "./mcpMockCatalog";

// 名称用于匹配本地化文案与分组。桌面端展示范围以会话授权后的目录为准。
export const toolGroups = {
  read_automations: "workspace",
  configure_automation: "workspace",
  run_automation: "workspace",
  propose_automation: "workspace",
  get_message: "mail",
  list_attachments: "files",
  read_attachment: "files",
  read_draft_attachment: "files",
  list_knowledge_files: "files",
  read_knowledge_file: "files",
  list_business_resources: "business",
  read_business_data: "business",
  read_linked_mailbox: "mail",
  list_conversations: "conversations",
  get_conversation: "conversations",
  list_accounts: "mail",
  list_folders: "mail",
  search_messages: "mail",
  get_thread: "mail",
  search_contacts: "mail",
  list_drafts: "drafts",
  get_draft: "drafts",
  create_draft: "drafts",
  update_draft: "drafts",
  ui_open_compose_prefill: "drafts",
  open_draft_in_app: "drafts",
  delete_draft: "drafts",
  list_calendar_events: "calendar",
  upsert_calendar_event: "calendar",
  set_calendar_completed: "calendar",
  update_messages: "mail",
  set_reply_reminder: "mail",
  upsert_inbox_rule: "rulesAndSettings",
  upsert_label: "rulesAndSettings",
  upsert_contact: "rulesAndSettings",
  configure_auto_reply: "rulesAndSettings",
  configure_smart_filing: "rulesAndSettings",
  update_business_preferences: "rulesAndSettings",
  send_draft: "outbox",
  get_outbox_status: "outbox",
  cancel_outbox_job: "outbox",
  get_workspace_context: "workspace",
  ui_navigate: "workspace",
  ui_highlight_messages: "workspace",
} as const;

export type MailToolName = keyof typeof toolGroups;
export type MailGroup = (typeof toolGroups)[MailToolName] | "other";
export function isMailTool(name: string): name is MailToolName {
  return Object.prototype.hasOwnProperty.call(toolGroups, name);
}

type Request<T> = Promise<T[] | null> & { cancel?: () => void };

export function listMailTools(): Request<AgentToolInfo> {
  if (isWailsDesktop()) return ListMailMcpTools();
  return Promise.resolve(mockMailTools());
}

export function listCodexServers(turnId: string): Request<McpServerInfo> {
  if (isWailsDesktop()) return ListCodexMcpServers(turnId);
  return Promise.resolve([]);
}
