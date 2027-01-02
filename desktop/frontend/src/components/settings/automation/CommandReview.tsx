import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { commandLabels, taskSummary, type Task } from "./tasks";
import type { useAutomations } from "./useAutomations";

export function CommandReview({
  task,
  controls,
}: {
  task: Task;
  controls: ReturnType<typeof useAutomations>;
}) {
  const { t } = useI18n();
  const original = controls.state?.tasks.find(
    (item) => item.id === task.edit?.id,
  );
  const stale = !original || task.edit?.revision !== original.revision;
  return (
    <section className="omni-card">
      <strong>
        {t(commandLabels[task.operation ?? ""] ?? "automation.confirmAction")} ·{" "}
        {task.name}
      </strong>
      <span className="text-xs text-muted">
        {[
          taskSummary(task),
          task.engine,
          task.options?.model,
          task.runId && t("automation.runNumber", { id: task.runId }),
        ]
          .filter(Boolean)
          .join(" · ")}
      </span>
      {task.operation === "retry" && (
        <span>{t("automation.rerunWarning")}</span>
      )}
      {task.operation === "trial" && <span>{t("automation.trialNote")}</span>}
      {(stale || controls.error) && (
        <span role="alert">
          {stale ? t("automation.staleEdit") : controls.error}
        </span>
      )}
      <div className="settings-actions">
        <Button
          size="sm"
          variant="ghost"
          disabled={controls.busy}
          onClick={() => controls.remove(task)}
        >
          {t("automation.discard")}
        </Button>
        <Button
          size="sm"
          disabled={controls.busy || stale}
          onClick={() => void controls.manage(task, "approve")}
        >
          {t("automation.confirmAction")}
        </Button>
      </div>
    </section>
  );
}
