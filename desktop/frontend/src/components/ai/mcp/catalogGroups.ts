import type { AgentToolInfo } from "../../../../bindings/omnimail/internal/mcpserver/models";
import type { McpServerInfo } from "../../../../bindings/omnimail/internal/agentharness/models";
import { t } from "../../../i18n";
import {
  isMailTool,
  toolGroups,
  type MailGroup,
} from "../../../services/agentMcpApi";
import type { IconName } from "../../common/Icon";

export type ToolOption = {
  name: string;
  label: string;
  detail?: string;
  access?: string;
};
export type ToolSection = {
  id: string;
  title: string;
  source: string;
  icon: IconName;
  status?: string;
  tools: ToolOption[];
};

const sections: [MailGroup, IconName][] = [
  ["mail", "mail"],
  ["conversations", "mail"],
  ["files", "folder"],
  ["business", "workspace"],
  ["rulesAndSettings", "adjustments"],
  ["drafts", "pen"],
  ["calendar", "calendar"],
  ["outbox", "send"],
  ["workspace", "workspace"],
  ["other", "plug"],
];

export function mailSections(mail: AgentToolInfo[]): ToolSection[] {
  const groups = new Map<MailGroup, ToolOption[]>();
  for (const { name, readOnly, approval } of mail) {
    const id = isMailTool(name) ? name : undefined;
    const group = id ? toolGroups[id] : "other";
    const options = groups.get(group) ?? [];
    options.push({
      name,
      label: id ? t(`agentTools.${id}`) : name,
      detail: id ? t(`agentTools.${id}Detail`) : undefined,
      access: t(
        approval
          ? "agentTools.approval"
          : readOnly
            ? "agentTools.read"
            : "agentTools.local",
      ),
    });
    groups.set(group, options);
  }
  return sections.flatMap(([id, icon]) => {
    const tools = groups.get(id);
    return tools
      ? [{ id, icon, title: t(`agentTools.${id}`), source: "OmniMail", tools }]
      : [];
  });
}

export function serverSections(servers: McpServerInfo[]): ToolSection[] {
  return servers.map(({ name, status, tools }) => ({
    id: "codex:" + name,
    title: name,
    source: name,
    icon: "server",
    status,
    tools: (tools ?? []).map((tool) => ({
      name: tool.name,
      label: tool.title || tool.name,
    })),
  }));
}

export function statusLabel(status: string) {
  switch (status) {
    case "starting":
      return t("agentTools.checking");
    case "connected":
    case "ready":
      return t("agentTools.connected");
    case "disabled":
      return t("agentTools.disabled");
    case "authenticationRequired":
      return t("agentTools.auth");
    case "cancelled":
    case "failed":
      return t("agentTools.notConnected");
    case "notStarted":
      return t("agentTools.available");
    default:
      return t("agentTools.configured");
  }
}

export function matchingTools(section: ToolSection, search: string) {
  const query = search.trim().toLowerCase();
  if (!query) return section.tools;
  return section.tools.filter((tool) =>
    [
      section.source,
      section.title,
      tool.name,
      tool.label,
      tool.detail,
      tool.access,
    ].some((part) => part?.toLowerCase().includes(query)),
  );
}
