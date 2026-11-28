import type { ConnectRequest } from "../services/backendClient.ts";
import type { EmailAccount, ProviderId } from "../types/account.ts";
import {
  buildOAuthSyncTask,
  buildTestingTask,
  findInFlightByEmail,
  reconcileTaskListWithSync,
  resetTaskForRetry,
  restoreOverlayForDraft,
  sweepRestoredTasks,
} from "./accountConnectHelpers.ts";
import {
  runCredentialConnectFlow,
  type ConnectControllerDeps,
  type StartCredentialConnectPayload,
} from "./accountConnectRunner.ts";
import {
  cloneDraftSnapshot,
  normalizeConnectEmail,
  wipeDraftSecretInPlace,
  type AccountConnectTask,
} from "./accountConnectTasks.ts";
import { createConnectTimerBag } from "./accountConnectTimers.ts";
import type { LiveSyncProgress } from "./syncProgress.ts";

export type { ConnectControllerDeps, StartCredentialConnectPayload };

export function createAccountConnectController(
  initDeps: ConnectControllerDeps,
) {
  let deps = initDeps;
  let tasks: AccountConnectTask[] = [];
  let epoch = 0;
  let seq = 0;
  const listeners = new Set<() => void>();
  const timers = createConnectTimerBag();
  const restoredById = new Map<string, AccountConnectTask>();
  const ignoredLive = new Map<string, LiveSyncProgress>();

  const emit = () => listeners.forEach((fn) => fn());
  const updateTask = (
    id: string,
    fn: (t: AccountConnectTask) => AccountConnectTask,
  ) => {
    tasks = tasks.map((item) => (item.id === id ? fn(item) : item));
    emit();
  };
  const purgeTask = (id: string) => {
    timers.clearAllForTask(id);
    ignoredLive.delete(id);
    tasks.forEach((t) => {
      if (t.id === id) wipeDraftSecretInPlace(t.draft);
    });
    tasks = tasks.filter((t) => t.id !== id);
    emit();
  };

  function dismissTask(id: string): void {
    wipeDraftSecretInPlace(restoredById.get(id)?.draft);
    restoredById.delete(id);
    const target = tasks.find((t) => t.id === id);
    if (!target || target.exiting) return;
    timers.clearStep(id);
    timers.clearDone(id);
    wipeDraftSecretInPlace(target.draft);
    updateTask(id, (t) => ({ ...t, draft: undefined, exiting: true }));
    timers.scheduleExit(id, () => purgeTask(id));
  }

  function startCredentialConnect(p: StartCredentialConnectPayload): string {
    const active = findInFlightByEmail(tasks, p.req.email, p.replaceTaskId);
    if (active) return active.id;
    if (p.replaceTaskId) {
      wipeDraftSecretInPlace(restoredById.get(p.replaceTaskId)?.draft);
      restoredById.delete(p.replaceTaskId);
      purgeTask(p.replaceTaskId);
    }
    const norm = normalizeConnectEmail(p.req.email);
    tasks.forEach((t) => {
      if (
        t.phase === "connect-failed" &&
        normalizeConnectEmail(t.email) === norm
      ) {
        purgeTask(t.id);
      }
    });

    const taskId = `conn-${Date.now()}-${++seq}`;
    const myEpoch = epoch;
    const draftCopy = cloneDraftSnapshot(p.draft);
    const reqCopy: ConnectRequest = { ...p.req };
    tasks = [
      ...tasks,
      buildTestingTask(taskId, p.accountName, reqCopy.email, draftCopy),
    ];
    emit();
    timers.startStep(taskId, () =>
      updateTask(taskId, (t) =>
        t.phase === "testing" && t.handshakeStepIndex < 3
          ? { ...t, handshakeStepIndex: t.handshakeStepIndex + 1 }
          : t,
      ),
    );
    void runCredentialConnectFlow({
      taskId,
      myEpoch,
      getEpoch: () => epoch,
      isTaskActive: (id) => tasks.some((t) => t.id === id && !t.exiting),
      clearStepTimer: timers.clearStep,
      updateTask,
      draftCopy,
      reqCopy,
      getDeps: () => deps,
    });
    return taskId;
  }

  return {
    updateDeps: (next: ConnectControllerDeps) => {
      deps = next;
    },
    subscribe: (fn: () => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
    getTasks: () => tasks,
    getTask: (id?: string) =>
      id ? (tasks.find((t) => t.id === id) ?? restoredById.get(id)) : undefined,
    releaseUnusedRestores: (activeId?: string) =>
      sweepRestoredTasks(restoredById, activeId),
    startCredentialConnect,
    trackOAuthInitialSync: (p: {
      accountId: string;
      provider: ProviderId;
      accountName: string;
      email: string;
    }) => {
      const dup = tasks.find((t) => !t.exiting && t.accountId === p.accountId);
      if (dup) return dup.id;
      const id = `oauth-${Date.now()}-${++seq}`;
      tasks = [...tasks, buildOAuthSyncTask(id, p)];
      emit();
      return id;
    },
    reconcileSync: (
      progressMap: ReadonlyMap<string, LiveSyncProgress>,
      accounts: readonly EmailAccount[],
    ) => {
      const res = reconcileTaskListWithSync(
        tasks,
        progressMap,
        accounts,
        ignoredLive,
      );
      tasks = res.nextTasks;
      res.doneIds.forEach((id) =>
        timers.scheduleDone(id, () => dismissTask(id)),
      );
      if (res.changed) emit();
    },
    expandFailedTask: (id: string) => {
      const t = tasks.find((item) => item.id === id && !item.exiting);
      if (!t?.draft) return;
      const draftCopy = cloneDraftSnapshot(t.draft);
      restoredById.set(id, { ...t, draft: draftCopy });
      purgeTask(id);
      deps.setOverlay(restoreOverlayForDraft(id, draftCopy));
    },
    retrySyncIssue: (
      id: string,
      progressMap?: ReadonlyMap<string, LiveSyncProgress>,
    ) => {
      const t = tasks.find((item) => item.id === id && !item.exiting);
      if (!t?.accountId) return;
      const cur = progressMap?.get(t.accountId);
      if (cur) ignoredLive.set(id, cur);
      updateTask(id, resetTaskForRetry);
      deps.triggerSyncAccount(t.accountId);
    },
    pauseAutoDismiss: (id: string) =>
      timers.pauseDone(id) &&
      updateTask(id, (t) => ({ ...t, pausedAutoDismiss: true })),
    resumeAutoDismiss: (id: string) =>
      timers.resumeDone(id, () => dismissTask(id)) &&
      updateTask(id, (t) => ({ ...t, pausedAutoDismiss: false })),
    dismissTask,
    resetAllTasks: () => {
      epoch += 1;
      timers.clearAll();
      ignoredLive.clear();
      sweepRestoredTasks(restoredById);
      tasks.forEach((t) => wipeDraftSecretInPlace(t.draft));
      if (tasks.length > 0) {
        tasks = [];
        emit();
      }
    },
  };
}
