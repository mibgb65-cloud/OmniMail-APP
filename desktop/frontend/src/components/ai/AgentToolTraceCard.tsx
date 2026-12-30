import { useId, useState } from "react";
import { useI18n } from "../../i18n";
import type { AgentToolTraceItem } from "../../types/agent";
import { Icon } from "../common/Icon";
import { Button } from "../ui/button";
import { activityIcon, activityLabel } from "./collaboration/activity";
import {
  AgentCollapseChevron,
  AgentCollapsePanel,
  normalizeDisplayTraces,
} from "./AgentCollapsePanel";

type Actions = {
  onOpenDraft: (draftId: string) => void;
  onFocusApproval: (approvalId: string) => void;
};

function traceStatus(status: string) {
  switch (status) {
    case "invalid":
      return "omni.invalidArguments";
    case "running":
      return "agentCopilot.toolTraceRunning";
    case "pending_approval":
      return "agentCopilot.toolTracePendingApproval";
    case "redacted":
      return "agentCopilot.toolTraceRedacted";
    case "blocked_sensitive":
      return "agentCopilot.toolTraceBlocked";
    case "denied":
      return "agentCopilot.toolTraceDenied";
    case "error":
      return "collab.stepFailed";
    case "interrupted":
      return "collab.interrupted";
    default:
      return "agentCopilot.toolTraceAllowed";
  }
}
function needsReview({ status }: AgentToolTraceItem) {
  return ["error", "denied", "invalid", "blocked_sensitive"].includes(status);
}
function traceState(item: AgentToolTraceItem) {
  return item.toolName === "invalid_call" ? "invalid" : item.status;
}

function TraceStep({
  item,
  onFocusApproval,
  onOpenDraft,
}: Actions & { item: AgentToolTraceItem }) {
  const { t } = useI18n();
  const { toolName: tool, summary, durationMs, draftId, approvalId } = item;
  const status = traceState(item);
  const name = activityLabel({ tool });
  const statusText = t(traceStatus(status));
  const detail = [tool, summary, statusText].filter(Boolean).join(" · ");
  const pending = status === "pending_approval" || !!approvalId;
  const action =
    pending && approvalId
      ? () => onFocusApproval(approvalId)
      : !pending && draftId
        ? () => onOpenDraft(draftId)
        : null;
  const showStatus = statusText !== t("agentCopilot.toolTraceAllowed");
  return (
    <div className="agent-trace-row" data-status={status} title={detail}>
      <Icon
        name={
          needsReview(item)
            ? "alertCircle"
            : status === "running"
              ? "clock"
              : activityIcon({ tool })
        }
        size={15}
      />
      <span className="truncate agent-step-title">{name}</span>
      {action ? (
        <Button variant="plain" className="agent-step-action" onClick={action}>
          {t(
            pending
              ? "agentCopilot.toolTracePendingApproval"
              : "agentCopilot.toolTraceOpenDraft",
          )}
        </Button>
      ) : showStatus ? (
        <span className="agent-step-status">{statusText}</span>
      ) : (
        <span className="agent-step-time" aria-label={statusText}>
          {durationMs > 0 ? (
            durationMs >= 1000 ? (
              (durationMs / 1000).toFixed(1) + " s"
            ) : (
              durationMs + " ms"
            )
          ) : (
            <Icon name="check" size={14} />
          )}
        </span>
      )}
      {status === "invalid" && summary && (
        <span className="agent-step-reason">{summary}</span>
      )}
    </div>
  );
}

export function AgentToolTraceCard({
  traces,
  live,
  ...actions
}: Actions & { traces: AgentToolTraceItem[]; live?: boolean }) {
  const { t, isEn } = useI18n();
  const id = useId();
  const [open, setOpen] = useState<boolean>();
  const steps = normalizeDisplayTraces(traces);
  if (!steps.length) return null;
  const pending = steps.find(
    (item) => item.status === "pending_approval" || !!item.approvalId,
  );
  const current = [...steps]
    .reverse()
    .find((item) => item.status === "running");
  const failed = steps.some(
    (item) => traceState(item) !== "invalid" && needsReview(item),
  );
  const invalid = steps.some((item) => traceState(item) === "invalid");
  const expanded = open ?? !!pending;
  let summary = t("agentCopilot.toolTraceHeader", { count: steps.length });
  if (pending) summary = t("agentCopilot.toolTracePendingApproval");
  else if (current) {
    const title =
      !isEn &&
      /[\u4e00-\u9fff]/.test(current.summary) &&
      current.summary !== "MCP 工具调用"
        ? current.summary.split(" · ")[0]
        : activityLabel({ tool: current.toolName });
    summary = title + " · " + t("agentCopilot.toolTraceRunning");
  } else if (failed) summary += " · " + t("agentCopilot.toolTraceIssue");
  else if (invalid) summary += " · " + t("omni.argumentCorrections");
  const last =
    live && !expanded && !pending && !current ? steps.at(-1) : undefined;
  if (last) {
    summary = t("omni.lastStep", {
      count: steps.length,
      tool: activityLabel({ tool: last.toolName }),
    });
    if (last.status !== "allowed")
      summary += " · " + t(traceStatus(traceState(last)));
  }
  return (
    <div className="agent-trace-card" data-open={expanded}>
      <Button
        variant="plain"
        className="agent-trace-head"
        title={last ? summary : undefined}
        aria-expanded={expanded}
        aria-controls={id}
        onClick={() => setOpen(!expanded)}
      >
        {last && (
          <Icon name={needsReview(last) ? "alertCircle" : "check"} size={14} />
        )}
        <span className="truncate">{summary}</span>
        <AgentCollapseChevron open={expanded} />
      </Button>
      <AgentCollapsePanel open={expanded} id={id}>
        <div className="agent-trace-list">
          {steps.map((item, index) => (
            <TraceStep key={item.toolName + index} item={item} {...actions} />
          ))}
        </div>
      </AgentCollapsePanel>
    </div>
  );
}
