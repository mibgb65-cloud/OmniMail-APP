import { AutomationSessionRun } from "../../../../bindings/omnimail/services/agentservice";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { parseBackendError } from "../../../services/backendClient";
import type { Run } from "../../settings/automation/tasks";
import { useState, useEffect, type ReactNode } from "react";
import { useI18n } from "../../../i18n";
import { useAutomations } from "../../settings/automation/useAutomations";
import { TaskEditor } from "../../settings/automation/TaskEditor";
import { CommandReview } from "../../settings/automation/CommandReview";
import { Button } from "../../ui/button";
import { Activity } from "./Activity";
import { Tasks, useTaskConversation } from "./useTaskConversation";
import "./conversation.css";

export function TaskConversation({ children }: { children: ReactNode }) {
  const { workspace, agentStore } = useApp();
  const { t } = useI18n();
  const profile = workspace.activeProfileId;
  const session = agentStore?.activeSessionId;
  const known = agentStore?.sessionsByEngine?.[agentStore.activeEngine]?.find(
    (item) => item.id === session,
  );
  const needsTasks =
    agentStore?.activeEngine !== "omni" ||
    (!!session &&
      (!known ||
        !!known.automationId ||
        agentStore.activeTurns.some(
          (turn) => turn.progress?.omni?.proposals?.length,
        )));
  const controls = useAutomations(undefined, undefined, undefined, needsTasks);
  const [record, setRecord] = useState<Run>();
  const [failure, setFailure] = useState<{
    session: string;
    message: string;
  }>();
  const current = session
    ? controls.state?.runs.find((item) => item.sessionId === session)
    : undefined;
  useEffect(() => {
    if (
      !session ||
      !isWailsDesktop() ||
      current ||
      !controls.state ||
      (known && !known.automationId)
    )
      return;
    let active = true;
    void AutomationSessionRun(profile, session)
      .then((item) => {
        if (active) {
          setRecord(item ?? undefined);
          setFailure(undefined);
        }
      })
      .catch((e) => {
        if (active)
          setFailure({ session, message: parseBackendError(e).message });
      });
    return () => {
      active = false;
    };
  }, [profile, session, controls.state, current, known]);
  const run = current ?? (record?.sessionId === session ? record : undefined);
  return (
    <Tasks.Provider value={{ ...controls, sessionRun: run }}>
      {children}
      {failure && failure.session === session && !run && (
        <span role="alert">{failure.message}</span>
      )}
      {controls.saved && (
        <span role="status" className="text-xs text-muted">
          {t("automation.commandDone")}
        </span>
      )}
    </Tasks.Provider>
  );
}

export function SessionActivity() {
  const controls = useTaskConversation();
  if (!controls?.sessionRun) return null;
  return (
    <>
      <Activity run={controls.sessionRun} controls={controls} />
      {controls.error && <span role="alert">{controls.error}</span>}
    </>
  );
}

export function TurnTasks({ turn }: { turn: string }) {
  const controls = useTaskConversation();
  const { t } = useI18n();
  const [collapsed, setCollapsed] = useState(false);
  if (!controls?.state) return null;
  const tasks = controls.state.tasks;
  const proposals = tasks.filter(
    (item) => item.originTurn === turn && item.proposedBy,
  );

  return (
    <>
      {proposals.map((task) =>
        task.operation ? (
          <CommandReview key={task.id} task={task} controls={controls} />
        ) : (
          <div key={task.id} className="task-chat-editor">
            {collapsed ? (
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setCollapsed(false)}
              >
                {t("automation.reviewHere")} · {task.name}
              </Button>
            ) : (
              <TaskEditor
                initial={task}
                busy={controls.busy}
                error={controls.error}
                cancel={() => setCollapsed(true)}
                save={controls.save}
                remove={controls.remove}
                original={tasks.find((item) => item.id === task.edit?.id)}
                choices={tasks.filter(
                  (item) =>
                    !item.proposedBy &&
                    !item.archived &&
                    item.id !== task.edit?.id,
                )}
              />
            )}
          </div>
        ),
      )}
    </>
  );
}
