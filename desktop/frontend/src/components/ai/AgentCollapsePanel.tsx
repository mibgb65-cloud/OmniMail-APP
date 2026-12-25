import type { ReactNode } from "react";
import type { AgentToolTraceItem } from "../../types/agent";
import { Icon } from "../common/Icon";

export function AgentCollapseChevron({ open }: { open: boolean }) {
  return (
    <span
      className="agent-collapse-chevron"
      data-open={open ? "true" : "false"}
      aria-hidden="true"
    >
      <Icon name={open ? "chevronDown" : "chevronRight"} size={12} />
    </span>
  );
}

export function AgentCollapsePanel({
  open,
  id,
  children,
}: {
  open: boolean;
  id: string;
  children: ReactNode;
}) {
  return (
    <div
      id={id}
      className="agent-collapse-shell"
      data-open={open ? "true" : "false"}
      aria-hidden={!open}
      inert={!open}
    >
      <div className="agent-collapse-inner">{children}</div>
    </div>
  );
}

function extractOmnimailEchoTool(rawName: string): string | null {
  const trimmed = rawName
    .trim()
    .replace(/^Run\s+/i, "")
    .trim();
  for (const pfx of ["mcp__omnimail__", "mcp_omnimail_"]) {
    if (trimmed.startsWith(pfx)) {
      return trimmed.slice(pfx.length);
    }
  }
  return null;
}

export function normalizeDisplayTraces(
  traces: AgentToolTraceItem[],
): AgentToolTraceItem[] {
  if (traces.length <= 1) return traces;
  const canonicalNames = new Set<string>();
  for (const item of traces) {
    if (!extractOmnimailEchoTool(item.toolName)) {
      canonicalNames.add(item.toolName);
    }
  }
  const out: AgentToolTraceItem[] = [];
  for (const item of traces) {
    const echoTarget = extractOmnimailEchoTool(item.toolName);
    if (echoTarget && canonicalNames.has(echoTarget)) {
      continue;
    }
    const prev = out.at(-1);
    if (
      prev &&
      (!item.callId || item.callId === prev.callId) &&
      prev.toolName === item.toolName &&
      prev.summary === item.summary &&
      prev.status === item.status &&
      !item.draftId &&
      !item.approvalId
    ) {
      continue;
    }
    out.push(echoTarget ? { ...item, toolName: echoTarget } : item);
  }
  return out;
}
