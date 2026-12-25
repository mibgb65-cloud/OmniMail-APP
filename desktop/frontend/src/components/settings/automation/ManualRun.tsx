import { useEffect, useState } from "react";
import {
  ListAutomations,
  RunAutomationSelection,
  RunAutomationView,
} from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { CustomSelect } from "../../common/CustomSelect";
import { ModalShell } from "../../common/ModalShell";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { ViewLabel } from "./ViewLabel";
import { actionLabel } from "./workflow";
import type { Task } from "./tasks";

export function ManualRun({ ids }: { ids: string[] }) {
  const { workspace, mailStore, toastStore } = useApp();
  const profile = workspace.activeProfileId;
  const { t } = useI18n();
  const [view] = useState(() => mailStore.listScope());
  const [scope, setScope] = useState(ids.length ? "selected" : "view");
  const [tasks, setTasks] = useState<Task[]>();
  const [choice, setChoice] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const task = tasks?.find((item) => item.id === choice) ?? tasks?.[0];
  const close = () => workspace.setOverlay({ type: "none" });
  useEffect(() => {
    let alive = true;
    const request = isWailsDesktop()
      ? ListAutomations(profile)
      : Promise.resolve({ tasks: [] });
    void request.then(
      ({ tasks }) => {
        if (alive)
          setTasks(
            (tasks ?? []).filter(
              (item) =>
                item.enabled &&
                item.workflow?.event === "manual" &&
                !item.proposedBy,
            ),
          );
      },
      (err) => {
        if (alive) setError(parseBackendError(err).message);
      },
    );
    return () => {
      alive = false;
    };
  }, [profile]);
  async function run() {
    if (!task || busy) return;
    setBusy(true);
    setError("");
    try {
      const count =
        scope === "selected"
          ? await RunAutomationSelection(profile, task.id, task.revision, ids)
          : await RunAutomationView(
              profile,
              task.id,
              task.revision,
              view,
              scope === "thread" ? ids[0] : "",
            );
      close();
      toastStore.pushToast({
        tone: "success",
        title: t("workflow.manualDone", { count }),
      });
    } catch (err) {
      setError(parseBackendError(err).message);
    } finally {
      setBusy(false);
    }
  }
  const scopes = [{ value: "view", label: t("workflow.runView") }];
  if (ids.length === 1)
    scopes.unshift({ value: "thread", label: t("workflow.runThread") });
  if (ids.length)
    scopes.unshift({
      value: "selected",
      label: t("workflow.runSelected", { count: ids.length }),
    });
  return (
    <ModalShell
      heading={t("workflow.runTitle")}
      onClose={() => {
        if (!busy) close();
      }}
      maxWidth={530}
      footer={
        <>
          <Button
            variant="ghost"
            disabled={busy}
            onClick={() =>
              workspace.setOverlay({
                type: "settings",
                tab: "automation",
                automationSeed: { manual: true },
              })
            }
          >
            <Icon name="plus" size={15} />
            {t("workflow.manualCreate")}
          </Button>
          <div className="settings-actions">
            <Button variant="secondary" disabled={busy} onClick={close}>
              {t("common.cancel")}
            </Button>
            <Button disabled={!task || busy} onClick={() => void run()}>
              {t("automation.runNow")}
            </Button>
          </div>
        </>
      }
    >
      <div className="settings-row">
        <span className="settings-field-title">{t("workflow.runScope")}</span>
        <CustomSelect
          value={scope}
          ariaLabel={t("workflow.runScope")}
          options={scopes}
          onChange={setScope}
        />
      </div>
      {scope === "view" && <ViewLabel view={view} />}
      {task && (
        <>
          <CustomSelect
            fullWidth
            value={task.id}
            ariaLabel={t("automation.name")}
            options={(tasks ?? []).map((item) => ({
              label: item.name,
              value: item.id,
            }))}
            onChange={setChoice}
          />
          <div className="settings-card">
            <strong>
              {task.workflow?.actions
                ?.map((a) => actionLabel(a.type))
                .join(" → ")}
            </strong>
            {task.prompt && (
              <div className="settings-field-description">{task.prompt}</div>
            )}
            <span className="text-xs text-muted">
              {t("workflow.manualConfirm")}
            </span>
          </div>
        </>
      )}
      {!task && !error && (
        <span role="status">
          {t(tasks ? "workflow.manualEmpty" : "automation.loading")}
        </span>
      )}
      {error && (
        <span className="settings-form-error" role="alert">
          {error}
        </span>
      )}
      <div>
        <Button
          disabled={busy}
          size="sm"
          variant="ghost"
          onClick={() =>
            workspace.setOverlay({
              type: "settings",
              tab: "automation",
              automationSeed: { view },
            })
          }
        >
          <Icon name="zap" size={15} />
          {t("workflow.viewSave")}
        </Button>
      </div>
    </ModalShell>
  );
}
