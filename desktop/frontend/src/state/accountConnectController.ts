import type { EmailAccount } from "../types/account.ts";
import {
  reconcileTaskListWithSync,
  resetTaskForRetry,
  restoreOverlayForDraft,
  sweepRestoredTasks,
} from "./accountConnectHelpers.ts";
import type {
  ConnectControllerDeps,
  StartCredentialConnectPayload,
} from "./accountConnectRunner.ts";
import {
  createConnectStarters,
  type ConnectStarterHost,
} from "./accountConnectStarters.ts";
import {
  cloneDraftSnapshot,
  wipeDraftSecretInPlace,
  type AccountConnectTask,
} from "./accountConnectTasks.ts";
import { createConnectTimerBag } from "./accountConnectTimers.ts";
import {
  runAgentSyncRetry,
  type AgentRunnerContext,
  type StartMuseConnectPayload,
  type StartWorkBuddyConnectPayload,
} from "./agentConnectRunner.ts";
import { createOAuthConnectBridge } from "./oauthConnectBridge.ts";
import type { LiveSyncProgress } from "./syncProgress.ts";

export type {
  ConnectControllerDeps,
  StartCredentialConnectPayload,
  StartMuseConnectPayload,
  StartWorkBuddyConnectPayload,
};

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
  const purgeTaskNoEmit = (id: string) => {
    timers.clearAllForTask(id);
    ignoredLive.delete(id);
    tasks.forEach((t) => t.id === id && wipeDraftSecretInPlace(t.draft));
    tasks = tasks.filter((t) => t.id !== id);
  };
  const startStepTimer = (taskId: string) =>
    timers.startStep(taskId, () =>
      updateTask(taskId, (t) =>
        t.phase === "testing" && t.handshakeStepIndex < 3
          ? { ...t, handshakeStepIndex: t.handshakeStepIndex + 1 }
          : t,
      ),
    );

  function dismissTask(id: string): void {
    wipeDraftSecretInPlace(restoredById.get(id)?.draft);
    restoredById.delete(id);
    const target = tasks.find((t) => t.id === id);
    if (!target || target.exiting) return;
    timers.clearStep(id);
    timers.clearDone(id);
    wipeDraftSecretInPlace(target.draft);
    updateTask(id, (t) => ({ ...t, draft: undefined, exiting: true }));
    timers.scheduleExit(id, () => (purgeTaskNoEmit(id), emit()));
  }

  const makeAgentCtx = (
    taskId: string,
    myEpoch: number,
  ): AgentRunnerContext => ({
    taskId,
    myEpoch,
    getEpoch: () => epoch,
    isTaskActive: (id) => tasks.some((t) => t.id === id && !t.exiting),
    clearStepTimer: timers.clearStep,
    scheduleDone: (id) => timers.scheduleDone(id, () => dismissTask(id)),
    updateTask,
    getDeps: () => deps,
  });

  const sharedHost: ConnectStarterHost = {
    nextTaskId: (prefix) => `${prefix}-${Date.now()}-${++seq}`,
    getEpoch: () => epoch,
    getDeps: () => deps,
    getTasks: () => tasks,
    setTasks: (next) => (tasks = next),
    restoredById,
    purgeTaskNoEmit,
    startStepTimer,
    clearStepTimer: timers.clearStep,
    updateTask,
    emit,
    makeAgentCtx,
  };

  const starters = createConnectStarters(sharedHost);
  const oauthBridge = createOAuthConnectBridge(sharedHost);

  return {
    updateDeps: (next: ConnectControllerDeps) => (deps = next),
    subscribe: (fn: () => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
    getTasks: () => tasks,
    getTask: (id?: string) =>
      id ? (tasks.find((t) => t.id === id) ?? restoredById.get(id)) : undefined,
    getOAuthSession: oauthBridge.getSession,
    ensureOAuthSession: oauthBridge.ensureSession,
    cancelWaitingOAuthSession: oauthBridge.cancelWaitingSession,
    handleOAuthProgress: oauthBridge.handleProgress,
    handleOAuthResult: oauthBridge.handleResult,
    releaseUnusedRestores: (activeId?: string) =>
      sweepRestoredTasks(restoredById, activeId),
    ...starters,
    reconcileSync(
      progressMap: ReadonlyMap<string, LiveSyncProgress>,
      accounts: readonly EmailAccount[],
    ) {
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
    expandFailedTask(id: string) {
      const t = tasks.find((item) => item.id === id && !item.exiting);
      if (!t?.draft) return;
      const draftCopy = cloneDraftSnapshot(t.draft);
      restoredById.set(id, { ...t, draft: draftCopy });
      purgeTaskNoEmit(id);
      emit();
      deps.setOverlay(restoreOverlayForDraft(id, draftCopy));
    },
    retrySyncIssue(
      id: string,
      progressMap?: ReadonlyMap<string, LiveSyncProgress>,
    ) {
      const t = tasks.find((item) => item.id === id && !item.exiting);
      if (!t) return;
      if (t.source === "workbuddy" || t.source === "muse") {
        updateTask(id, resetTaskForRetry);
        void runAgentSyncRetry(makeAgentCtx(id, epoch), t.source);
        return;
      }
      if (!t.accountId) return;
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
    resetAllTasks() {
      epoch += 1;
      oauthBridge.reset();
      timers.clearAll();
      ignoredLive.clear();
      sweepRestoredTasks(restoredById);
      tasks.forEach((t) => wipeDraftSecretInPlace(t.draft));
      tasks = [];
      emit();
    },
  };
}
