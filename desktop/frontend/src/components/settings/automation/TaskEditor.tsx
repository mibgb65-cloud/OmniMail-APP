import { Label } from "../../ui/label";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Textarea } from "../../ui/textarea";
import { SettingDescription } from "../SettingDescription";
import { MailTrigger, TimeTrigger } from "./TriggerFields";
import { newTask, validateTask, type Task } from "./tasks";

type Props = {
  initial: Task;
  busy: boolean;
  error: string;
  cancel: () => void;
  save: (task: Task) => void;
  remove: (task: Task) => void;
};

export function TaskEditor({
  initial,
  busy,
  error,
  cancel,
  save,
  remove,
}: Props) {
  const { t } = useI18n();
  const [task, setTask] = useState(() => ({
    ...initial,
    enabled: initial.proposedBy ? true : initial.enabled,
  }));
  const [removing, setRemoving] = useState(false);
  const [validation, setValidation] = useState("");
  const patch = (fields: Partial<Task>) => {
    setValidation("");
    setTask((prev) => ({ ...prev, ...fields }));
  };
  const mail = task.cadence === "mail";
  const action = task.proposedBy
    ? t("automation.confirmEnable")
    : task.id
      ? t("common.save")
      : t("automation.saveEnable");
  const submit = () => {
    const issue = validateTask(task);
    setValidation(issue);
    if (!issue) save(task);
  };
  return (
    <section className="settings-card automation-editor">
      {task.proposedBy && (
        <div className="settings-row">
          <SettingDescription
            heading={t("automation.source", { name: task.proposedBy })}
            desc={t("automation.reviewNote")}
          />
        </div>
      )}
      <Label className="settings-row">
        <span className="settings-field-title">{t("automation.name")}</span>
        <Input
          autoFocus
          value={task.name}
          maxLength={80}
          onChange={(e) => patch({ name: e.target.value })}
          placeholder={t("automation.nameHint")}
        />
      </Label>
      <div className="settings-row">
        <SettingDescription
          heading={t("automation.trigger")}
          desc={t(mail ? "automation.mailHint" : "automation.timeHint")}
        />
        <div
          className="settings-choice"
          role="group"
          aria-label={t("automation.trigger")}
        >
          <Button
            className="settings-choice-item"
            variant="plain"
            aria-pressed={!mail}
            onClick={() => {
              if (!mail) return;
              const defaults = newTask();
              patch({
                cadence: "daily",
                localTime: task.localTime || defaults.localTime,
                localDate: task.localDate || defaults.localDate,
              });
            }}
          >
            <Icon name="clock" size={16} />
            {t("automation.time")}
          </Button>
          <Button
            className="settings-choice-item"
            variant="plain"
            aria-pressed={mail}
            onClick={() => patch({ cadence: "mail" })}
          >
            <Icon name="mail" size={16} />
            {t("automation.mail")}
          </Button>
        </div>
      </div>
      {mail ? (
        <MailTrigger task={task} patch={patch} />
      ) : (
        <TimeTrigger task={task} patch={patch} />
      )}
      <Label className="settings-field">
        <span className="settings-field-title">{t("automation.prompt")}</span>
        <Textarea
          className="input"
          rows={4}
          value={task.prompt}
          maxLength={12000}
          onChange={(e) => patch({ prompt: e.target.value })}
          placeholder={t(
            mail ? "automation.promptMail" : "automation.promptScheduled",
          )}
        />
      </Label>
      <span className="text-xs text-muted">{t("automation.context")}</span>
      {(validation || error) && (
        <div className="settings-form-error" role="alert">
          {validation || error}
        </div>
      )}
      {removing ? (
        <div className="settings-actions settings-save-bar">
          <span className="automation-remove-hint text-xs">
            {t("automation.removeHint", { name: task.name })}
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
            {t("automation.remove")}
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
              <Icon name="trash" size={15} />
              {t("automation.remove")}
            </Button>
          )}
          <Button size="sm" variant="ghost" disabled={busy} onClick={cancel}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            disabled={busy || !task.name.trim() || !task.prompt.trim()}
            onClick={submit}
          >
            {busy ? t("automation.saving") : action}
          </Button>
        </div>
      )}
    </section>
  );
}
