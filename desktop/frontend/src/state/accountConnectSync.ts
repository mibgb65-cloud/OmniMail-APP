import type { EmailAccount } from "../types/account.ts";
import type { AccountConnectTask } from "./accountConnectTasks.ts";
import type { LiveSyncProgress } from "./syncProgress.ts";

export function isAccountSettledConnected(
  acc?: Pick<EmailAccount, "status" | "lastSyncedAt">,
): boolean {
  if (!acc || acc.status !== "connected") return false;
  const synced = (acc.lastSyncedAt ?? "").trim();
  return Boolean(
    synced &&
    synced !== "尚未同步" &&
    synced.toLowerCase() !== "never" &&
    synced.toLowerCase() !== "never synced",
  );
}

export function stepSyncingTask(
  task: AccountConnectTask,
  live: LiveSyncProgress | undefined,
  acc: Pick<EmailAccount, "status" | "lastSyncedAt"> | undefined,
  now: number,
  awaitingFreshSync = false,
): AccountConnectTask {
  if (
    task.phase !== "syncing" ||
    task.exiting ||
    !task.accountId ||
    task.source === "workbuddy" ||
    task.source === "muse"
  ) {
    return task;
  }
  if (live) {
    if (live.status === "syncing") {
      if (
        task.stageText === live.stage &&
        task.syncCurrent === live.current &&
        task.syncTotal === live.total
      ) {
        return task;
      }
      return {
        ...task,
        stageText: live.stage,
        syncCurrent: live.current,
        syncTotal: live.total,
      };
    }
    if (live.status === "done") {
      return {
        ...task,
        phase: "done",
        stageText: live.stage,
        syncCurrent: live.total > 0 ? live.total : task.syncCurrent,
        syncTotal: live.total > 0 ? live.total : task.syncTotal,
        completedAt: now,
        pausedAutoDismiss: false,
      };
    }
    return {
      ...task,
      phase: "sync-issue",
      stageText: live.stage,
      errorMessage: live.stage,
    };
  }
  if (!awaitingFreshSync && isAccountSettledConnected(acc)) {
    return {
      ...task,
      phase: "done",
      completedAt: now,
      pausedAutoDismiss: false,
    };
  }
  return task;
}

export function reconcileTaskListWithSync(
  tasks: AccountConnectTask[],
  progressMap: ReadonlyMap<string, LiveSyncProgress>,
  accounts: readonly EmailAccount[],
  ignoredLive: Map<string, LiveSyncProgress>,
): { nextTasks: AccountConnectTask[]; doneIds: string[]; changed: boolean } {
  const now = Date.now();
  let changed = false;
  const doneIds: string[] = [];
  const nextTasks = tasks.map((t) => {
    if (
      t.phase !== "syncing" ||
      t.exiting ||
      !t.accountId ||
      t.source === "workbuddy" ||
      t.source === "muse"
    ) {
      return t;
    }
    const raw = progressMap.get(t.accountId);
    const stale = ignoredLive.get(t.id);
    if (raw && stale && raw !== stale) ignoredLive.delete(t.id);
    const live = raw && raw === ignoredLive.get(t.id) ? undefined : raw;
    const acc = accounts.find((a) => a.id === t.accountId);
    const next = stepSyncingTask(t, live, acc, now, ignoredLive.has(t.id));
    if (next !== t) {
      changed = true;
      if (next.phase === "done") doneIds.push(t.id);
    }
    return next;
  });
  return { nextTasks, doneIds, changed };
}

export function resetTaskForRetry(
  item: AccountConnectTask,
): AccountConnectTask {
  return {
    ...item,
    phase: "syncing",
    stageText:
      item.source === "workbuddy" || item.source === "muse"
        ? item.stageText
        : undefined,
    errorMessage: undefined,
    syncCurrent: 0,
    syncTotal: 0,
    syncStartedAt: Date.now(),
  };
}
