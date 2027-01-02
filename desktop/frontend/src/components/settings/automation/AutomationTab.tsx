import { AssistantEntry } from "./AssistantEntry";
import type { Seed } from "./workflow";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { SettingDescription } from "../SettingDescription";
import { SettingsPage } from "../SettingsPage";
import { CommandReview } from "./CommandReview";
import { TaskEditor } from "./TaskEditor";
import { RunList } from "./RunList";
import { TaskList } from "./TaskList";
import { RunResult } from "./RunResult";
import { newTask, type Run } from "./tasks";
import { useAutomations } from "./useAutomations";
import "./automation.css";

export function AutomationTab({
  sender,
  seed,
  accountId,
  initialHistory,
  onConnect,
}: {
  seed?: Seed;
  sender?: string;
  initialHistory?: boolean;
  accountId?: string;
  onConnect: () => void;
}) {
  const { t } = useI18n();

  const controls = useAutomations(sender, accountId, seed);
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
        {editing.operation ? (
          <CommandReview task={editing} controls={controls} />
        ) : (
          <TaskEditor
            manage={controls.manage}
            key={editing.id}
            choices={(state?.tasks ?? []).filter(
              (t) => t.id !== (editing.edit?.id ?? editing.id) && !t.proposedBy,
            )}
            original={state?.tasks.find((task) => task.id === editing.edit?.id)}
            initial={editing}
            busy={busy}
            error={error}
            cancel={() => edit()}
            save={save}
            remove={remove}
          />
        )}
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
        <div className="settings-row settings-section-head">
          {history ? (
            <SettingDescription
              section
              heading={t("automation.historyNote")}
              desc={state && !state.runs.length && t("automation.noRuns")}
            />
          ) : (
            <SettingDescription
              section
              heading={tasksHeading}
              desc={t("automation.context")}
            />
          )}
          <div className="settings-actions">
            <Button
              variant="secondary"
              size="sm"
              disabled={busy}
              onClick={() => void refresh()}
            >
              {t("automation.refresh")}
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
                  {t("automation.new")}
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
          <h3 className="settings-section-title">
            {t("settings.automationConnectHeading")}
          </h3>
          <AssistantEntry />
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
