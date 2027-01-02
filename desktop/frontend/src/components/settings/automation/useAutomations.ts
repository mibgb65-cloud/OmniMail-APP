import { useCallback, useEffect, useRef, useState } from "react";
import {
  CancelTurn,
  CancelPendingAutomation,
  DeleteAutomation,
  ListAutomations,
  ManageAutomation,
  RunAutomationNow,
  SaveAutomation,
  SaveAutomationTrial,
} from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import {
  AGENT_EVENT_AUTOMATION,
  onAgentEvent,
} from "../../../state/agentEventDispatch";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { workflowFor } from "./events";
import type { Seed } from "./workflow";
import { newTask, type Task, type Run } from "./tasks";

export function useAutomations(
  sender?: string,
  accountId?: string,
  seed?: Seed,
  enabled = true,
) {
  const { workspace } = useApp();
  const profile = workspace.activeProfileId;
  const { t } = useI18n();
  const [state, setState] = useState<{
    tasks: Task[];
    runs: Run[];
    loadedAt: number;
  }>();
  const [editing, setEditing] = useState<Task | undefined>(() => {
    if (seed?.linked && seed.linked.profileId === profile)
      return seed.linked.task;
    if (sender) return newTask("mail", sender, accountId);
    if (seed?.ruleId) {
      const rule = workspace.rules.find((r) => r.id === seed.ruleId);
      return {
        ...newTask(),
        name: t("workflow.ruleName", { rule: rule?.name ?? "" }).slice(0, 80),
        workflow: {
          ...workflowFor("rule_hit"),
          target: seed.ruleId,
          accounts:
            rule && rule.accountScope !== "all" ? [rule.accountScope] : [],
        },
      };
    }
    if (seed?.view)
      return {
        ...newTask(),
        name: t("workflow.viewName"),
        workflow: {
          ...workflowFor("schedule"),
          filterMail: true,
          view: seed.view,
        },
      };
    if (seed?.manual) return { ...newTask(), workflow: workflowFor("manual") };
  });
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState(false);
  const [loadError, setLoadError] = useState("");
  const [error, setError] = useState("");
  const version = useRef(0);
  const alive = useRef(false);
  const review = useRef(seed?.reviewId);
  const refresh = useCallback(() => {
    const ticket = ++version.current;
    const request = isWailsDesktop()
      ? ListAutomations(profile)
      : Promise.resolve({ tasks: [], runs: [] });
    return request
      .then((data) => {
        if (!alive.current || ticket !== version.current) return;
        setState({
          tasks: data.tasks ?? [],
          runs: data.runs ?? [],
          loadedAt: Date.now(),
        });
        if (review.current) {
          const proposal = data.tasks?.find(
            (task) => task.id === review.current && task.proposedBy,
          );
          review.current = undefined;
          if (proposal) setEditing(proposal);
        }
        setLoadError("");
      })
      .catch((err) => {
        if (alive.current && ticket === version.current)
          setLoadError(parseBackendError(err).message || t("automation.error"));
      });
  }, [profile, t]);
  useEffect(() => {
    alive.current = true;
    if (enabled) void refresh();
    const off = onAgentEvent<{ profileId: string }>(
      AGENT_EVENT_AUTOMATION,
      (event) => {
        if (enabled && event.profileId === profile) void refresh();
      },
    );
    const refreshReceipts = () => {
      if (enabled) void refresh();
    };
    const offApproval = onAgentEvent(
      "omnimail:mcp:approval-updated",
      refreshReceipts,
    );
    const offOutbox = onAgentEvent("omnimail:outbox:updated", refreshReceipts);
    return () => {
      offApproval();
      offOutbox();
      alive.current = false;
      off();
    };
  }, [profile, refresh, enabled]);
  const edit = (task?: Task) => {
    setSaved(false);
    setError("");
    setEditing(task);
  };
  async function perform(action: () => Promise<unknown>, after?: () => void) {
    if (busy) return;
    setSaved(false);
    setError("");
    setBusy(true);
    try {
      if (!isWailsDesktop()) throw Error(t("codexUi.demo"));
      await action();
      if (!alive.current) return;
      after?.();
      await refresh();
    } catch (err) {
      if (alive.current) setError(parseBackendError(err).message);
    } finally {
      if (alive.current) setBusy(false);
    }
  }
  const manage = (task: Task, op: string, runId = 0) =>
    perform(
      () => ManageAutomation(profile, task.id, task.revision, op, runId),
      () => {
        edit();
        setSaved(true);
      },
    );
  const save = (task: Task, trial = false) =>
    void perform(
      () =>
        trial
          ? SaveAutomationTrial(profile, task)
          : SaveAutomation(profile, task),
      () => {
        edit();
        setSaved(true);
      },
    );
  const remove = (task: Task) =>
    void perform(
      () => DeleteAutomation(profile, task.id, task.revision),
      () => edit(),
    );
  const run = (task: Task) =>
    void perform(() => RunAutomationNow(profile, task.id, task.revision));
  const stop = (item: Run) => void perform(() => CancelTurn(item.turnId));
  useEffect(() => {
    if (!saved) return;
    const timer = window.setTimeout(() => setSaved(false), 3000);
    return () => window.clearTimeout(timer);
  }, [saved]);
  return {
    manage,
    loadedAt: state?.loadedAt ?? 0,
    state,
    busy,
    editing,
    edit,
    save,
    remove,
    saved,
    run,
    stop,
    cancelPending: (run: Run) =>
      void perform(() => CancelPendingAutomation(profile, run.id)),
    error,
    loadError,
    refresh,
  };
}
