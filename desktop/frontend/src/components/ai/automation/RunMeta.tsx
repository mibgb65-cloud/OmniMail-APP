import { useI18n, type TranslationKey } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { engineDisplayLabel } from "../../../state/agentTurnMerge";
import type { AgentEngineId } from "../../../types/agent";
import { Button } from "../../ui/button";
import { eventName } from "../../settings/automation/events";
import { actionLabel } from "../../settings/automation/workflow";
import {
  localTimestamp,
  runState,
  type Run,
} from "../../settings/automation/tasks";
const states: Record<string, TranslationKey> = {
  draft: "automation.draftSaved",
  pending_approval: "automation.pendingApproval",
  approved: "automation.approved",
  rejected: "automation.rejected",
  expired: "automation.expired",
  scheduled: "automation.outbox",
  queued: "automation.outbox",
  undo_pending: "automation.outbox",
  sending: "automation.sending",
  sent: "automation.sent",
  failed: "automation.sendFailed",
  failed_retry: "automation.deliveryRetry",
  canceled: "automation.cancelSend",
};

export function RunMeta({ run }: { run: Run }) {
  const { t, lang } = useI18n();
  const { composeStore, mcpStore } = useApp();
  const elapsed =
    run.started && run.finished ? Math.max(0, run.finished - run.started) : 0;
  return (
    <div className="task-run-meta">
      <span>
        {[
          run.trial && t("automation.trial"),
          t("automation.runNumber", { id: run.id }),
          runState(run),
          run.replay && t("automation.fromRun", { id: run.replay }),
        ]
          .filter(Boolean)
          .join(" · ")}
      </span>
      <span className="text-muted">
        {[
          localTimestamp(run.started || run.queuedAt, lang),
          run.event && eventName(run.event),
          run.count > 1 && t("workflow.items", { count: run.count }),
          run.revision && t("automation.taskRevision", { n: run.revision }),
          elapsed > 0 &&
            t("automation.elapsed", { seconds: (elapsed / 1000).toFixed(1) }),
        ]
          .filter(Boolean)
          .join(" · ")}
      </span>
      <span className="text-muted">
        {[
          run.engine
            ? engineDisplayLabel(run.engine as AgentEngineId)
            : run.turnId
              ? ""
              : t("automation.local"),
          run.provider,
          run.model ||
            (run.engine && run.engine !== "omni" && t("automation.current")),
          run.effort,
        ]
          .filter(Boolean)
          .join(" · ")}
      </span>
      {!!run.actions?.length && (
        <span>
          {t(
            run.status === "completed" && !run.trial
              ? "automation.applied"
              : "automation.planned",
          )}{" "}
          · {run.actions.map(actionLabel).join(" → ")}
        </span>
      )}
      {run.receipts?.map((item, i) => {
        const label = t(states[item.state ?? ""] ?? "automation.unknown");
        if (item.state === "draft" && item.draftId)
          return (
            <Button
              key={i}
              size="sm"
              variant="secondary"
              onClick={() => void composeStore.openSavedDraft(item.draftId!)}
            >
              {label}
            </Button>
          );
        if (item.state === "pending_approval" && item.approvalId)
          return (
            <Button
              key={i}
              size="sm"
              variant="secondary"
              onClick={() => mcpStore.setFocusedApprovalId(item.approvalId!)}
            >
              {label}
            </Button>
          );
        return (
          <span key={i}>
            {t("automation.receipt")} · {label}
          </span>
        );
      })}
    </div>
  );
}
