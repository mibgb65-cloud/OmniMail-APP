import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useAutomations } from "../../settings/automation/useAutomations";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { onceEnded, type Task } from "../../settings/automation/tasks";
import { TaskRuns } from "./TaskRuns";
import "./conversation.css";

export function TaskHistory({
  query,
  close,
  locked,
}: {
  query: string;
  close: () => void;
  locked: boolean;
}) {
  const controls = useAutomations();
  const { t } = useI18n();
  const [expanded, setExpanded] = useState("");
  const tasks = (controls.state?.tasks ?? []).filter(
    (task) =>
      !task.proposedBy &&
      task.name.toLowerCase().includes(query.trim().toLowerCase()),
  );
  const running = new Set(
    controls.state?.runs
      .filter((run) => run.status === "running")
      .map((run) => run.taskId),
  );
  function status(task: Task) {
    if (task.archived) return t("codexUi.archived");
    if (running.has(task.id)) return t("automation.running");
    if (onceEnded(task, controls.loadedAt)) return t("automation.ended");
    if (!task.enabled) return t("automation.paused");
  }
  return (
    <div className="task-conversations">
      {(controls.loadError || controls.error) && (
        <span role="alert">{controls.loadError || controls.error}</span>
      )}
      {!tasks.length && !controls.loadError && (
        <div className="agent-session-empty">
          {t(controls.state ? "automation.noTasks" : "automation.loading")}
        </div>
      )}
      {tasks.map((task) => (
        <div key={task.id}>
          <Button
            className="task-heading"
            title={task.name}
            variant="plain"
            aria-expanded={expanded === task.id}
            onClick={() => setExpanded(expanded === task.id ? "" : task.id)}
          >
            <Icon
              size={14}
              name={expanded === task.id ? "chevronDown" : "chevronRight"}
            />
            <span className="truncate">{task.name}</span>
            <small className="text-muted">{status(task)}</small>
          </Button>
          {expanded === task.id && (
            <TaskRuns
              task={task}
              running={running.has(task.id)}
              controls={controls}
              close={close}
              locked={locked}
            />
          )}
        </div>
      ))}
    </div>
  );
}
