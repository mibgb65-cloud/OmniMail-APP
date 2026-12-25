import type { AgentToolInfo } from "../../../../../bindings/omnimail/internal/mcpserver/models";
import type { McpClientKey, McpScope } from "../../../../types/mcp";
import { scopeLabels } from "../mcpPermissions";

export type Access = Pick<
  McpClientKey,
  "transport" | "scopes" | "allAccounts" | "sendPolicy" | "hourlySendLimit"
>;
export type Audience = "sidebar" | "background" | "mcp" | "api";
export type PermissionGroup = { scope: McpScope; tools: AgentToolInfo[] };

export function isScope(scope: string): scope is McpScope {
  return Object.prototype.hasOwnProperty.call(scopeLabels, scope);
}

export function catalogFor(catalog: AgentToolInfo[], audience: Audience) {
  switch (audience) {
    case "sidebar":
      return catalog.filter((tool) => tool.scope !== "run_automation");
    case "background":
      return catalog.filter((tool) => tool.background);
    case "mcp":
      return catalog.filter((tool) => !tool.internalOnly);
    case "api":
      return catalog.filter((tool) => tool.http && !tool.internalOnly);
  }
}

export function grantedTools(catalog: AgentToolInfo[], access: Access) {
  const granted = new Set<string>(access.scopes);
  if (access.sendPolicy === "disabled") granted.delete("send_mail");
  return catalogFor(catalog, access.transport).filter(
    (tool) =>
      granted.has(tool.scope) &&
      (!tool.allAccounts || access.allAccounts) &&
      (!tool.extraScope || granted.has(tool.extraScope)),
  );
}

export function groupTools(tools: AgentToolInfo[]): PermissionGroup[] {
  const groups: PermissionGroup[] = [];
  for (const scope of Object.keys(scopeLabels)) {
    const items = tools.filter((tool) => tool.scope === scope);
    if (items.length && isScope(scope)) groups.push({ scope, tools: items });
  }
  return groups;
}
