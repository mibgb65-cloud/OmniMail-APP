import { useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { SettingDescription } from "../SettingDescription";
import { SettingsPage } from "../SettingsPage";
import { TaskEditor } from "./TaskEditor";
import { RunList } from "./RunList";
import { TaskList } from "./TaskList";
import { RunResult } from "./RunResult";
import { newTask, type Run } from "./tasks";
import { useAutomations } from "./useAutomations";
import "./automation.css";

export function AutomationTab({
  sender,
  accountId,
  initialHistory,
  onConnect,
}: {
  sender?: string;
  initialHistory?: boolean;
  accountId?: string;
  onConnect: () => void;
}) {
  const { t } = useI18n();
  const controls = useAutomations(sender, accountId);
  const {
    busy,
    state,
    editing,
    edit,
    save,
    remove,
    error,
    refresh,
    loadError,
  } = controls;
  const [history, setHistory] = useState(Boolean(initialHistory));
  const [result, setResult] = useState<Run>();
  if (result) {
    const name = state?.tasks.find((task) => task.id === result.taskId)?.name;
    return (
      <RunResult run={result} name={name} back={() => setResult(undefined)} />
    );
  }
  if (editing) {
    const title = editing.proposedBy
      ? t("automation.review")
      : editing.id
        ? t("automation.edit")
        : t("automation.new");
    return (
      <SettingsPage
        key="editor"
        title={title}
        onBack={() => edit()}
        busy={busy}
      >
        <TaskEditor
          key={editing.id}
          initial={editing}
          busy={busy}
          error={error}
          cancel={() => edit()}
          save={save}
          remove={remove}
        />
      </SettingsPage>
    );
  }
  const count = state?.tasks.length;
  const tasksHeading = count
    ? t("automation.tasks", { count })
    : t("automation.template");
  return (
    <SettingsPage
      key={history ? "history" : "tasks"}
      title={t(history ? "automation.runs" : "automation.title")}
      onBack={history ? () => setHistory(false) : undefined}
      busy={busy}
    >
      <section className="settings-card">
        <div className="settings-row">
          {history ? (
            <SettingDescription
              heading={t("automation.historyNote")}
              desc={state && !state.runs.length && t("automation.noRuns")}
            />
          ) : (
            <SettingDescription
              heading={tasksHeading}
              desc={t("automation.context")}
            />
          )}
          <div className="settings-actions">
            <Button
              variant="icon"
              title={t("automation.refresh")}
              aria-label={t("automation.refresh")}
              disabled={busy}
              onClick={() => void refresh()}
            >
              <Icon name="refresh" size={15} />
            </Button>
            {!history && (
              <>
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={busy}
                  onClick={() => setHistory(true)}
                >
                  {t("automation.runs")}
                </Button>
                <Button
                  size="sm"
                  disabled={busy}
                  onClick={() => edit(newTask())}
                >
                  <Icon name="plus" size={14} /> {t("automation.new")}
                </Button>
              </>
            )}
          </div>
        </div>
        {controls.saved && !history && (
          <span className="text-xs text-muted" role="status">
            {t("automation.saved")}
          </span>
        )}
        {loadError && (
          <div className="settings-form-error" role="alert">
            {loadError}{" "}
            <Button variant="ghost" size="sm" onClick={() => void refresh()}>
              {t("common.retry")}
            </Button>
          </div>
        )}
        {error && (
          <div className="settings-form-error" role="alert">
            {error}
          </div>
        )}
        {!state && !loadError && (
          <span role="status">{t("automation.loading")}</span>
        )}
        {state &&
          (history ? (
            <RunList {...state} controls={controls} onResult={setResult} />
          ) : (
            <TaskList {...state} controls={controls} />
          ))}
      </section>
      {state && !history && (
        <div className="settings-card">
          <div className="settings-row">
            <SettingDescription
              heading={t("automation.plugin")}
              desc={t("automation.pluginNote")}
            />
            <Button size="sm" variant="secondary" onClick={onConnect}>
              {t("automation.connect")}
            </Button>
          </div>
        </div>
      )}
    </SettingsPage>
  );
}
