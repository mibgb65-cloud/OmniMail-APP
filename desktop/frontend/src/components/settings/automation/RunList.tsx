import { eventName } from "./events";
import { useI18n } from "../../../i18n";
import { SettingDescription } from "../SettingDescription";
import { Button } from "../../ui/button";
import { localTimestamp, runState, type Run, type Task } from "./tasks";
import type { useAutomations } from "./useAutomations";

type Controls = ReturnType<typeof useAutomations>;

export function RunList({
  tasks,
  runs,
  controls,
  onResult,
}: {
  tasks: Task[];
  runs: Run[];
  controls: Controls;
  onResult: (run: Run) => void;
}) {
  const { t, lang } = useI18n();
  const names = new Map(tasks.map((task) => [task.id, task.name]));
  return (
    <>
      {runs.map((run) => (
        <div className="settings-row" key={run.id}>
          <SettingDescription
            heading={
              run.name ||
              names.get(run.taskId) ||
              run.subject ||
              t("automation.unknownTask")
            }
            desc={[
              names.has(run.taskId) && run.subject,
              localTimestamp(run.queuedAt, lang),
              run.event && eventName(run.event),
              run.count > 1 && t("workflow.items", { count: run.count }),
              run.manual && run.event !== "manual" && t("automation.manual"),
              runState(run),
              run.engine,
              run.model,
              run.trial && t("automation.trial"),
            ]
              .filter(Boolean)
              .join(" · ")}
          />
          {["delayed", "queued"].includes(run.status) ? (
            <Button
              size="sm"
              variant="secondary"
              disabled={controls.busy}
              onClick={() => controls.cancelPending(run)}
            >
              {t("workflow.stopPending")}
            </Button>
          ) : run.status === "running" ? (
            <Button
              size="sm"
              variant="secondary"
              disabled={controls.busy}
              onClick={() => controls.stop(run)}
            >
              {t("automation.stop")}
            </Button>
          ) : run.sessionId ? (
            <Button
              size="sm"
              variant="secondary"
              disabled={controls.busy}
              onClick={() => onResult(run)}
            >
              {t("automation.result")}
            </Button>
          ) : (
            run.status !== "queued" &&
            run.turnId && (
              <span className="text-xs text-muted">
                {t("automation.deleted")}
              </span>
            )
          )}
        </div>
      ))}
    </>
  );
}
