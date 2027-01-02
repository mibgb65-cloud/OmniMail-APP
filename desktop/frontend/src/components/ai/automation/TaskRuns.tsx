import { useEffect, useState } from "react";
import {
  AutomationHistory,
  OpenAutomationRun,
} from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { parseBackendError } from "../../../services/backendClient";
import type { AgentEngineId } from "../../../types/agent";
import type { useAutomations } from "../../settings/automation/useAutomations";
import {
  onceEnded,
  type Run,
  type Task,
} from "../../settings/automation/tasks";
import { Button } from "../../ui/button";

import { canTrial } from "../../settings/automation/events";
import { Activity } from "./Activity";

type Controls = ReturnType<typeof useAutomations>;
export function TaskRuns({
  task,
  running,
  controls,
  close,
  locked,
}: {
  task: Task;
  running: boolean;
  controls: Controls;
  close: () => void;
  locked: boolean;
}) {
  const { t } = useI18n();
  const { workspace, agentStore } = useApp();
  const [runs, setRuns] = useState<Run[]>();
  const [error, setError] = useState("");
  const [before, setBefore] = useState(0);
  const profile = workspace.activeProfileId;
  useEffect(() => {
    let active = true;
    void AutomationHistory(profile, task.id, before)
      .then((list) => {
        if (active) {
          setRuns(list ?? []);
          setError("");
        }
      })
      .catch((e) => {
        if (active) setError(parseBackendError(e).message);
      });
    return () => {
      active = false;
    };
  }, [profile, task.id, before, controls.state]);
  async function open(run: Run) {
    if (locked) {
      setError(t("automation.busy"));
      return;
    }
    try {
      const session = await OpenAutomationRun(
        profile,
        run.id,
        agentStore.activeEngine,
      );
      const engine = session.engine as AgentEngineId;
      if (
        agentStore.activeEngine !== engine &&
        !(await agentStore.activateSessionEngine(engine))
      )
        return;
      if (await agentStore.selectSession(session.id, engine)) close();
    } catch (e) {
      setError(parseBackendError(e).message);
    }
  }
  return (
    <>
      <div className="task-run-controls">
        <Button
          size="sm"
          variant="ghost"
          onClick={() => void controls.refresh()}
        >
          {t("automation.refresh")}
        </Button>
        {!task.archived && !onceEnded(task, controls.loadedAt) && (
          <Button
            size="sm"
            variant="ghost"
            disabled={controls.busy || running}
            onClick={() =>
              void controls.manage(task, task.enabled ? "pause" : "resume")
            }
          >
            {t(task.enabled ? "automation.pauseTask" : "automation.resumeTask")}
          </Button>
        )}
        {task.archived ? (
          <Button
            size="sm"
            variant="ghost"
            disabled={controls.busy}
            onClick={() => void controls.manage(task, "restore")}
          >
            {t("automation.restoreTask")}
          </Button>
        ) : (
          <Button
            size="sm"
            variant="ghost"
            disabled={controls.busy || running}
            onClick={() => void controls.manage(task, "archive")}
          >
            {t("automation.archiveTask")}
          </Button>
        )}
      </div>
      <div className="task-run-controls">
        {!task.archived && canTrial(task.workflow) && (
          <Button
            variant="secondary"
            size="sm"
            title={t("automation.trialNote")}
            disabled={controls.busy || running}
            onClick={() => void controls.manage(task, "trial")}
          >
            {t("automation.trial")}
          </Button>
        )}
        {!task.archived && !["mail", "event"].includes(task.cadence) && (
          <Button
            size="sm"
            variant="secondary"
            disabled={controls.busy || running}
            onClick={() => controls.run(task)}
          >
            {t("automation.runNow")}
          </Button>
        )}
      </div>
      {error && <span role="alert">{error}</span>}
      {runs?.length === 0 && (
        <div className="agent-session-empty">{t("automation.noTaskRuns")}</div>
      )}
      {before > 0 && (
        <Button variant="ghost" size="sm" onClick={() => setBefore(0)}>
          {t("codexUi.back")}
        </Button>
      )}
      {runs?.map((run) => (
        <Activity
          key={run.id}
          controls={controls}
          run={run}
          open={() => void open(run)}
        />
      ))}
      {runs?.length === 100 && (
        <Button
          size="sm"
          variant="ghost"
          onClick={() => setBefore(runs[runs.length - 1].id)}
        >
          {t("automation.moreRuns")}
        </Button>
      )}
    </>
  );
}
