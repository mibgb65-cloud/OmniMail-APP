import { EventFields } from "./EventFields";
import { AccountScope } from "./AccountScope";
import { WorkflowActions } from "./WorkflowActions";
import { WorkflowFilters } from "./WorkflowFilters";
import { AgentFields } from "./AgentFields";
import { RunOptions } from "./RunOptions";
import { editable, changeEvent, scopeOf, type Workflow } from "./workflow";
import { canEditAccounts } from "./events";
import { Label } from "../../ui/label";
import { useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { AutomationReview } from "./AutomationReview";
import { TimeTrigger } from "./TriggerFields";
import { newTask, validateTask, type Task } from "./tasks";

type Props = {
  choices: Task[];
  original?: Task;
  initial: Task;
  busy: boolean;
  error: string;
  cancel: () => void;
  save: (task: Task) => void;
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
  function select(event: string) {
    if (w.event === event) return;
    const defaults = newTask();
    previous.current.set(scopeOf(w), w);
    const workflow = changeEvent(w, event);
    const source = previous.current.get(scopeOf(workflow));
    if (
      source &&
      scopeOf(workflow) !== scopeOf(w) &&
      (event !== "schedule" || workflow.filterMail)
    ) {
      const restored = changeEvent(source, event);
      workflow.mode = restored.mode;
      workflow.conditions = restored.conditions;
      workflow.exclude = restored.exclude;
      workflow.view = restored.view;
      workflow.skipAutomatic = restored.skipAutomatic;
    }
    patch({
      workflow,
      cadence: event === "schedule" ? "daily" : "event",
      localTime: task.localTime || defaults.localTime,
      localDate: task.localDate || defaults.localDate,
    });
  }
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
  const submit = () => {
    const issue = validateTask(task);
    setValidation(issue);
    if (!issue && !stale)
      save({
        ...task,
        engine: agent ? task.engine : "codex",
        prompt: agent ? task.prompt : "",
      });
  };
  return (
    <section className="settings-card automation-editor">
      <h3 className="settings-section-title">
        {t("settings.automationTaskHeading")}
      </h3>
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
            onClick={submit}
          >
            {busy ? t("automation.saving") : action}
          </Button>
        </div>
      )}
    </section>
  );
}
