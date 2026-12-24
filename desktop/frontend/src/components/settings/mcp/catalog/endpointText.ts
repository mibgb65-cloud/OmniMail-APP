import { t, type TranslationKey } from "../../../../i18n";
import { isMailTool } from "../../../../services/agentMcpApi";
import type { McpScope } from "../../../../types/mcp";
import { scopeLabels } from "../mcpPermissions";
import type { Access, Audience } from "./permissions";

const businessDetails = [
  ["read_meta", "access.businessMeta"],
  ["read_folders", "access.businessFolders"],
  ["read_contacts", "access.businessContacts"],
  ["read_calendar", "access.businessCalendar"],
] as const;

export function scopeTitle(
  scope: McpScope,
  audience: Audience,
  access?: Access,
): TranslationKey {
  const builtIn = audience === "sidebar" || audience === "background";
  if (scope === "read_body" && builtIn) return "access.internalBody";
  if (scope === "read_business")
    return builtIn ? "access.internalBusiness" : "access.business";
  if (scope === "ui_control") return "access.ui";
  if (scope === "send_mail")
    return access?.sendPolicy === "direct_controlled"
      ? "access.direct"
      : "access.send";
  return scopeLabels[scope];
}

export function endpointLabel(name: string) {
  return isMailTool(name) ? t(`agentTools.${name}`) : "";
}

export function endpointText(
  name: string,
  audience: Audience,
  access?: Access,
) {
  const builtIn = audience === "sidebar" || audience === "background";
  switch (name) {
    case "list_accounts":
      if (audience === "api") return t("access.apiAccounts");
      break;
    case "search_messages":
      if (builtIn || access?.scopes.includes("read_body"))
        return t("access.metaBody");
      return access
        ? t("access.metaOnly")
        : t("access.metaOnly") + " " + t("access.metaHint");
    case "get_thread":
      return t(audience === "api" ? "access.apiThread" : "access.thread");
    case "read_attachment":
      if (!builtIn) return t("access.attachmentExternal");
      break;
    case "get_workspace_context":
      return t("access.workspaceRead");
    case "send_draft":
      return access?.sendPolicy === "direct_controlled"
        ? t("access.directDetail", { limit: access.hourlySendLimit })
        : t("access.sendDetail");
    case "read_business_data":
      if (builtIn) return t("access.internalBusinessDetail");
      if (!access)
        return t("access.externalBusiness") + " " + t("access.businessExtra");
      return [
        t("access.externalBusiness"),
        ...businessDetails
          .filter(([scope]) => access.scopes.includes(scope))
          .map(([, key]) => t(key)),
      ].join(" ");
    case "list_calendar_events":
      if (!builtIn) return t("access.calendarExternal");
      break;
    case "propose_automation":
      return t("access.automationDetail");
  }
  return isMailTool(name) ? t(`agentTools.${name}Detail`) : name;
}
