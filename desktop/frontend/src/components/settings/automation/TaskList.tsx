import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { SettingDescription } from "../SettingDescription";
import { Button } from "../../ui/button";
import { Switch } from "../../ui/switch";
import {
  localTimestamp,
  newTask,
  taskSummary,
  type Run,
  type Task,
} from "./tasks";
import type { useAutomations } from "./useAutomations";

type Controls = ReturnType<typeof useAutomations>;

export function TaskList({
  tasks,
  runs,
  controls,
}: {
  tasks: Task[];
  runs: Run[];
  controls: Controls;
}) {
  const { t } = useI18n();
  const latest = new Map<string, Run>();
  for (const run of runs)
    if (!latest.has(run.taskId)) latest.set(run.taskId, run);
  if (tasks.length === 0)
    return (
      <>
        {(["brief", "mail"] as const).map((kind) => {
          const title = t(
            kind === "mail" ? "automation.reply" : "automation.brief",
          );
          return (
            <div className="settings-row automation-template" key={kind}>
              <SettingDescription
                heading={title}
                desc={t(
                  kind === "mail"
                    ? "automation.replyNote"
                    : "automation.briefNote",
                )}
              />
              <Button
                variant="secondary"
                size="sm"
                disabled={controls.busy}
                aria-label={t("automation.useTemplate") + " · " + title}
                onClick={() => controls.edit(newTask(kind))}
              >
                {t("automation.useTemplate")}
              </Button>
            </div>
          );
        })}
      </>
    );
  return (
    <>
      {tasks.map((task) => (
        <TaskRow
          key={task.id}
          task={task}
          run={latest.get(task.id)}
          controls={controls}
        />
      ))}
    </>
  );
}

function TaskRow({
  task,
  run,
  controls,
}: {
  task: Task;
  run?: Run;
  controls: Controls;
}) {
  const { t, lang } = useI18n();
  const { workspace } = useApp();
  const { busy, edit, save } = controls;
  const running = run?.status === "running";
  const pending = run?.status === "queued";
  const onceFinished =
    task.cadence === "once" &&
    !task.enabled &&
    Date.parse(task.localDate + "T" + task.localTime) <= controls.loadedAt;
  const detail = [taskSummary(task)];
  if (task.accountId)
    detail.push(
      workspace.accounts.find((a) => a.id === task.accountId)?.email ??
        t("automation.removed"),
    );
  if (running) detail.push(t("automation.running"));
  else if (task.proposedBy) detail.push(t("automation.pending"));
  else if (!task.enabled && !pending)
    detail.push(t(onceFinished ? "automation.ended" : "automation.paused"));
  else if (task.nextAt)
    detail.push(
      t("automation.scheduled", { when: localTimestamp(task.nextAt, lang) }),
    );
  return (
    <div className="settings-row">
      <SettingDescription
        heading={
          running ? (
            task.name
          ) : (
            <Button
              className="automation-task-title"
              variant="plain"
              disabled={busy}
              onClick={() => edit(task)}
            >
              {task.name}
            </Button>
          )
        }
        desc={detail.join(" · ")}
      />
      <div className="settings-actions">
        {task.proposedBy ? (
          <Button
            variant="secondary"
            size="sm"
            onClick={() => edit(task)}
            disabled={busy}
          >
            {t("automation.review")}
          </Button>
        ) : running ? (
          <Button
            size="sm"
            variant="secondary"
            disabled={busy}
            onClick={() => controls.stop(run)}
          >
            {t("automation.stop")}
          </Button>
        ) : (
          <>
            {pending ? (
              <span className="text-xs text-muted">
                {t("automation.queued")}
              </span>
            ) : (
              task.cadence !== "mail" && (
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={busy}
                  onClick={() => controls.run(task)}
                >
                  {t("automation.runNow")}
                </Button>
              )
            )}
            <Button
              variant="ghost"
              size="sm"
              disabled={busy}
              aria-label={t("common.edit") + " · " + task.name}
              onClick={() => edit(task)}
            >
              {t("common.edit")}
            </Button>
            <Switch
              checked={task.enabled}
              disabled={busy}
              aria-label={t("automation.switch", { name: task.name })}
              onCheckedChange={(enabled) => {
                if (onceFinished) {
                  edit({ ...task, enabled });
                  return;
                }
                save({ ...task, enabled });
              }}
            />
          </>
        )}
      </div>
    </div>
  );
}
