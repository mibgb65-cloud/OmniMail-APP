import type { TranslationKey } from "../../../i18n";
import type { McpScope } from "../../../types/mcp";

export const scopeLabels = {
  read_meta: "mcp.permMetadata",
  read_body: "mcp.permBody",
  read_folders: "mcp.permFolders",
  read_attachments: "mcp.permAttachments",
  write_draft: "mcp.permDraft",
  send_mail: "mcp.permSend",
  ui_control: "mcp.permUiControl",
  run_automation: "workflow.clientRun",
  propose_automation: "codexUi.proposeAutomation",
  read_calendar: "mcp.permReadCalendar",
  write_calendar: "mcp.permWriteCalendar",
  manage_mail: "access.permManageMail",
  read_contacts: "mcp.permContacts",
  read_knowledge: "mcp.permKnowledge",
  read_business: "mcp.permBusiness",
  manage_settings: "access.permManageSettings",
} as const satisfies Record<McpScope, TranslationKey>;

export const workspaceScopes: McpScope[] = [
  "read_contacts",
  "read_knowledge",
  "read_business",
  "manage_settings",
];

export function updateScope(
  scopes: McpScope[],
  scope: McpScope,
  enabled: boolean,
): McpScope[] {
  if (!enabled)
    return scopes.filter(
      (value) =>
        value !== scope &&
        (scope !== "read_body" || value !== "read_attachments"),
    );
  const next = new Set(scopes).add(scope);
  if (scope === "read_attachments") next.add("read_body");
  return [...next];
}
