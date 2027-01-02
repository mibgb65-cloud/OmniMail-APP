import { useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import type { Run } from "../../settings/automation/tasks";
import { RunMeta } from "./RunMeta";
import type { useAutomations } from "../../settings/automation/useAutomations";

type Controls = ReturnType<typeof useAutomations>;
const terminal = new Set([
  "completed",
  "failed",
  "skipped",
  "cancelled",
  "interrupted",
]);
export function Activity({
  run,
  controls,
  open,
}: {
  run: Run;
  controls: Controls;
  open?: () => void;
}) {
  const { t } = useI18n();
  const [confirm, setConfirm] = useState(false);
  const task = controls.state?.tasks.find((item) => item.id === run.taskId);
  const finished = terminal.has(run.status);
  const sent = run.receipts?.some((item) => item.state === "sent");
  const blocked = run.receipts?.some((item) =>
    [
      "pending_approval",
      "approved",
      "scheduled",
      "queued",
      "undo_pending",
      "sending",
      "failed_retry",
      "failed",
    ].includes(item.state ?? ""),
  );
  const canRetry =
    task &&
    !task.archived &&
    task.workflow?.event !== "before_send" &&
    !run.changed &&
    !blocked &&
    finished;
  return (
    <section className="omni-card">
      {(!open || (run.name && run.name !== task?.name)) && (
        <strong>{run.name || task?.name || t("automation.unknownTask")}</strong>
      )}
      {run.subject && (
        <span className="truncate" title={run.subject}>
          {run.subject}
        </span>
      )}
      <RunMeta run={run} />
      {blocked && finished && (
        <span className="text-xs">{t("automation.delivery")}</span>
      )}
      {confirm && canRetry && (
        <span className="text-xs">
          {t(sent ? "automation.sentReplay" : "automation.rerunWarning")}
        </span>
      )}
      <div className="task-run-controls">
        {open && (run.sessionId || finished) && (
          <Button
            variant="secondary"
            size="sm"
            onClick={open}
            disabled={controls.busy}
          >
            {t("automation.followUp")}
          </Button>
        )}
        {canRetry && (
          <Button
            variant={confirm ? "secondary" : "ghost"}
            size="sm"
            disabled={controls.busy}
            onClick={() => {
              if (!confirm) setConfirm(true);
              else
                void controls
                  .manage(task, "retry", run.id)
                  .then(() => setConfirm(false));
            }}
          >
            {t(confirm ? "automation.confirmAction" : "automation.retryRun")}
          </Button>
        )}
        {confirm && canRetry && (
          <Button variant="ghost" size="sm" onClick={() => setConfirm(false)}>
            {t("common.cancel")}
          </Button>
        )}
        {["queued", "delayed"].includes(run.status) && (
          <Button
            size="sm"
            variant="ghost"
            onClick={() => controls.cancelPending(run)}
          >
            {t("workflow.stopPending")}
          </Button>
        )}
        {run.status === "running" && (
          <Button size="sm" variant="ghost" onClick={() => controls.stop(run)}>
            {t("automation.stop")}
          </Button>
        )}
      </div>
    </section>
  );
}
