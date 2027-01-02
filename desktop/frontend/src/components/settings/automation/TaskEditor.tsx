import { EventFields } from "./EventFields";
import { AccountScope } from "./AccountScope";
import { WorkflowActions } from "./WorkflowActions";
import { WorkflowFilters } from "./WorkflowFilters";
import { AgentFields } from "./AgentFields";
import { RunOptions } from "./RunOptions";
import { selectedEvent } from "./selectedEvent";
import { editable, type Workflow } from "./workflow";
import { canTrial, canEditAccounts } from "./events";
import { Label } from "../../ui/label";
import { useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { AutomationReview } from "./AutomationReview";
import { TimeTrigger } from "./TriggerFields";
import { validateTask, type Task } from "./tasks";

type Props = {
  choices: Task[];
  manage?: (task: Task, op: string) => Promise<void>;
  original?: Task;
  initial: Task;
  busy: boolean;
  error: string;
  cancel: () => void;
  save: (task: Task, trial?: boolean) => void;
  remove: (task: Task) => void;
};

export function TaskEditor({
  initial,
  original,
  choices,
  busy,
  error,
  cancel,
  save,
  remove,
  manage,
}: Props) {
  const { t } = useI18n();
  const [task, setTask] = useState<Task>(() => editable(initial));
  const [removing, setRemoving] = useState(false);
  const [validation, setValidation] = useState("");
  const patch = (fields: Partial<Task>) => {
    setValidation("");
    setTask((prev) => ({ ...prev, ...fields }));
  };
  const w = task.workflow!;
  const previous = useRef(new Map<string, Workflow>());
  const agent = w.actions?.some((a) => a.type === "agent");
  function change(update: Partial<Workflow>) {
    patch({ workflow: { ...w, ...update } });
  }
  const select = (event: string) =>
    patch(selectedEvent(w, task, previous.current, event));
  const stale = Boolean(task.edit && original?.revision !== task.edit.revision);
  const discard = t(
    task.proposedBy ? "automation.discard" : "automation.remove",
  );
  const action = task.edit
    ? t("automation.applyEdit")
    : task.proposedBy
      ? t("automation.confirmEnable")
      : task.id
        ? t("common.save")
        : t("automation.saveEnable");
  const submit = (trial = false) => {
    const issue = validateTask(task);
    setValidation(issue);
    if (!issue && !stale)
      save(
        {
          ...task,
          engine: agent ? task.engine : "codex",
          options: agent ? task.options : undefined,
          prompt: agent ? task.prompt : "",
        },
        trial,
      );
  };
  return (
    <section className="settings-card automation-editor">
      {task.proposedBy && (
        <AutomationReview task={task} {...{ original, choices, stale }} />
      )}
      <Label className="settings-row">
        <span className="settings-field-title">{t("automation.name")}</span>
        <Input
          autoFocus={!task.proposedBy}
          value={task.name}
          maxLength={80}
          onChange={(e) => patch({ name: e.target.value })}
          placeholder={t("automation.nameHint")}
        />
      </Label>
      <EventFields w={w} change={change} choices={choices} select={select} />
      {w.event === "schedule" && (
        <TimeTrigger task={task} patch={patch} w={w} change={change} />
      )}
      {canEditAccounts(w) && <AccountScope w={w} change={change} />}
      <WorkflowFilters w={w} change={change} />
      <WorkflowActions w={w} change={change} />
      {agent && (
        <AgentFields
          key={`agent-${w.event}`}
          task={task}
          patch={patch}
          w={w}
          change={change}
        />
      )}
      {w.event !== "before_send" && (
        <RunOptions key={`options-${w.event}`} w={w} change={change} />
      )}
      {(validation || error) && (
        <div className="settings-form-error" role="alert">
          {validation || error}
        </div>
      )}
      {removing ? (
        <div className="settings-actions settings-save-bar">
          <span className="automation-remove-hint text-xs">
            {task.proposedBy
              ? t("automation.discardHint")
              : t("automation.removeHint", { name: task.name })}
          </span>
          <Button
            size="sm"
            variant="ghost"
            disabled={busy}
            onClick={() => setRemoving(false)}
          >
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            variant="destructive"
            disabled={busy}
            onClick={() => remove(task)}
          >
            {discard}
          </Button>
        </div>
      ) : (
        <div className="settings-actions settings-save-bar">
          {manage && task.id && !task.proposedBy && (
            <Button
              variant="ghost"
              size="sm"
              disabled={busy}
              onClick={() => void manage(initial, "archive")}
            >
              {t("automation.archiveTask")}
            </Button>
          )}
          {task.id && (
            <Button
              size="sm"
              variant="ghost"
              className="automation-remove"
              disabled={busy}
              onClick={() => setRemoving(true)}
            >
              {discard}
            </Button>
          )}
          {!task.edit && (!task.id || task.proposedBy) && canTrial(w) && (
            <Button
              size="sm"
              variant="secondary"
              disabled={busy}
              title={t("automation.trialNote")}
              onClick={() => submit(true)}
            >
              {t("automation.saveTrial")}
            </Button>
          )}
          <Button size="sm" variant="ghost" disabled={busy} onClick={cancel}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            disabled={
              busy ||
              stale ||
              !task.name.trim() ||
              Boolean(agent && !task.prompt.trim())
            }
            onClick={() => submit()}
          >
            {busy ? t("automation.saving") : action}
          </Button>
        </div>
      )}
    </section>
  );
}
