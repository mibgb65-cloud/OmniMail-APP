import type { ProviderId } from "../types/account.ts";
import type { OverlayModal } from "../types/ui.ts";
import {
  isAccountSettledConnected,
  reconcileTaskListWithSync,
  resetTaskForRetry,
  stepSyncingTask,
} from "./accountConnectSync.ts";
import {
  normalizeConnectEmail,
  wipeDraftSecretInPlace,
  type AccountConnectTask,
  type ConnectDraftSnapshot,
} from "./accountConnectTasks.ts";

export {
  isAccountSettledConnected,
  reconcileTaskListWithSync,
  resetTaskForRetry,
  stepSyncingTask,
};

export function findInFlightByEmail(
  tasks: readonly AccountConnectTask[],
  rawEmail: string,
  replaceTaskId?: string,
): AccountConnectTask | undefined {
  const norm = normalizeConnectEmail(rawEmail);
  if (!norm) return undefined;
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
    oauthFlowId?: string;
  },
): AccountConnectTask {
  return {
    id,
    oauthFlowId: p.oauthFlowId,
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
  switch (draft.kind) {
    case "provider-guide":
      return {
        type: "provider-guide",
        provider: draft.provider,
        restoreTaskId: taskId,
      };
    case "manual-imap":
      return { type: "manual-imap", restoreTaskId: taskId };
    case "oauth":
      return {
        type: "oauth-flow",
        provider: draft.provider,
        stage: "incomplete",
        restoreTaskId: taskId,
      };
    case "workbuddy":
      return { type: "workbuddy-connect", restoreTaskId: taskId };
    case "muse":
      return { type: "muse-connect", restoreTaskId: taskId };
  }
}

export function buildTestingTask(
  id: string,
  accountName: string,
  email: string,
  draft: ConnectDraftSnapshot,
): AccountConnectTask {
  const provider: ProviderId =
    draft.kind === "provider-guide" || draft.kind === "oauth"
      ? draft.provider
      : draft.kind === "manual-imap"
        ? draft.detectedProvider
        : draft.kind === "workbuddy"
          ? "workbuddy"
          : "muse";
  return {
    id,
    source: draft.kind,
    provider,
    accountName,
    email: email.trim(),
    phase: "testing",
    handshakeStepIndex: 0,
    syncCurrent: 0,
    syncTotal: 0,
    draft,
  };
}
