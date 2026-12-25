import type { AgentToolInfo } from "../../bindings/omnimail/internal/mcpserver/models";
import type { McpScope } from "../types/mcp";
import type { MailToolName } from "./agentMcpApi";

// 浏览器演示使用合成数据。桌面端从 ListMailMcpTools 读取同一结构。
const scopes = {
  read_meta: ["list_accounts", "search_messages"],
  read_body: ["get_message", "get_thread"],
  read_folders: ["list_folders"],
  read_attachments: ["list_attachments", "read_attachment"],
  write_draft: [
    "create_draft",
    "update_draft",
    "list_drafts",
    "get_draft",
    "delete_draft",
    "open_draft_in_app",
  ],
  send_mail: ["send_draft", "get_outbox_status", "cancel_outbox_job"],
  ui_control: [
    "get_workspace_context",
    "ui_navigate",
    "ui_open_compose_prefill",
    "ui_highlight_messages",
  ],
  run_automation: ["run_automation"],
  propose_automation: [
    "propose_automation",
    "read_automations",
    "configure_automation",
  ],
  read_calendar: ["list_calendar_events"],
  write_calendar: ["upsert_calendar_event", "set_calendar_completed"],
  manage_mail: ["update_messages", "set_reply_reminder"],
  read_contacts: ["search_contacts"],
  read_knowledge: ["list_knowledge_files", "read_knowledge_file"],
  read_business: [
    "list_conversations",
    "get_conversation",
    "read_draft_attachment",
    "read_linked_mailbox",
    "list_business_resources",
    "read_business_data",
  ],
  manage_settings: [
    "upsert_inbox_rule",
    "upsert_label",
    "upsert_contact",
    "configure_auto_reply",
    "configure_smart_filing",
    "update_business_preferences",
  ],
} satisfies Record<McpScope, MailToolName[]>;

const http: Partial<Record<MailToolName, string>> = {
  list_accounts: "GET /api/v1/accounts",
  search_messages: "GET /api/v1/messages",
  get_thread: "GET /api/v1/threads/{id}",
};

export function mockMailTools(): AgentToolInfo[] {
  return Object.entries(scopes).flatMap(([scope, names]) =>
    names.map((name) => ({
      name,
      scope,
      http: http[name],
      readOnly: /^(list|get|search|read)_/.test(name),
      approval: name === "send_draft",
      internalOnly: [
        "read_automations",
        "configure_automation",
        "get_message",
        "list_conversations",
        "get_conversation",
        "read_linked_mailbox",
        "read_draft_attachment",
      ].includes(name),
      background: ![
        "read_automations",
        "configure_automation",
        "ui_navigate",
        "ui_highlight_messages",
        "ui_open_compose_prefill",
        "open_draft_in_app",
        "delete_draft",
        "cancel_outbox_job",
        "propose_automation",
        "run_automation",
        "upsert_inbox_rule",
        "upsert_label",
        "upsert_contact",
        "configure_auto_reply",
        "configure_smart_filing",
        "update_business_preferences",
      ].includes(name),
      allAccounts: [
        "read_contacts",
        "read_business",
        "read_knowledge",
        "manage_settings",
      ].includes(scope),
      extraScope:
        scope === "read_attachments"
          ? "read_body"
          : name === "ui_open_compose_prefill"
            ? "write_draft"
            : undefined,
    })),
  );
}
