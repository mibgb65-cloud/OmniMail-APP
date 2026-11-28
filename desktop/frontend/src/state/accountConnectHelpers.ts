import type { EmailAccount, ProviderId } from "../types/account.ts";
import type { OverlayModal } from "../types/ui.ts";
import {
  normalizeConnectEmail,
  stepSyncingTask,
  wipeDraftSecretInPlace,
  type AccountConnectTask,
  type ConnectDraftSnapshot,
} from "./accountConnectTasks.ts";
import type { LiveSyncProgress } from "./syncProgress.ts";

export function findInFlightByEmail(
  tasks: readonly AccountConnectTask[],
  rawEmail: string,
  replaceTaskId?: string,
): AccountConnectTask | undefined {
  const norm = normalizeConnectEmail(rawEmail);
  return tasks.find(
    (t) =>
      !t.exiting &&
      t.id !== replaceTaskId &&
      (t.phase === "testing" || t.phase === "syncing") &&
      normalizeConnectEmail(t.email) === norm,
  );
}

export function sweepRestoredTasks(
  restoredById: Map<string, AccountConnectTask>,
  activeId?: string,
): void {
  restoredById.forEach((item, id) => {
    if (id !== activeId) {
      wipeDraftSecretInPlace(item.draft);
      item.draft = undefined;
      restoredById.delete(id);
    }
  });
}

export function buildOAuthSyncTask(
  id: string,
  p: {
    accountId: string;
    provider: ProviderId;
    accountName: string;
    email: string;
  },
): AccountConnectTask {
  return {
    id,
    source: "oauth",
    provider: p.provider,
    accountName: p.accountName,
    email: p.email,
    accountId: p.accountId,
    phase: "syncing",
    handshakeStepIndex: 3,
    syncCurrent: 0,
    syncTotal: 0,
    syncStartedAt: Date.now(),
  };
}

export function restoreOverlayForDraft(
  taskId: string,
  draft: ConnectDraftSnapshot,
): OverlayModal {
  return draft.kind === "provider-guide"
    ? {
        type: "provider-guide",
        provider: draft.provider,
        restoreTaskId: taskId,
      }
    : { type: "manual-imap", restoreTaskId: taskId };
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
    if (t.phase !== "syncing" || t.exiting || !t.accountId) return t;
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

export function buildTestingTask(
  id: string,
  accountName: string,
  email: string,
  draft: ConnectDraftSnapshot,
): AccountConnectTask {
  return {
    id,
    source: draft.kind,
    provider:
      draft.kind === "provider-guide" ? draft.provider : draft.detectedProvider,
    accountName,
    email: email.trim(),
    phase: "testing",
    handshakeStepIndex: 0,
    syncCurrent: 0,
    syncTotal: 0,
    draft,
  };
}

export function resetTaskForRetry(
  item: AccountConnectTask,
): AccountConnectTask {
  return {
    ...item,
    phase: "syncing",
    stageText: undefined,
    errorMessage: undefined,
    syncCurrent: 0,
    syncTotal: 0,
    syncStartedAt: Date.now(),
  };
}
