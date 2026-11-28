import type { ManualImapFormState } from "../components/onboarding/ManualImapFields.tsx";
import type { ConnectionTestReport } from "../services/backendClient.ts";
import type { EmailAccount, ProviderId } from "../types/account.ts";
import type { LiveSyncProgress } from "./syncProgress.ts";

export const HANDSHAKE_STEP_INTERVAL_MS = 310;
export const DONE_AUTO_DISMISS_MS = 3500;
export const TASK_EXIT_MS = 180;
export const MAX_VISIBLE_DOCK_CARDS = 3;

export type ConnectTaskSource = "provider-guide" | "manual-imap" | "oauth";

export type ConnectTaskPhase =
  "testing" | "syncing" | "done" | "connect-failed" | "sync-issue";

export interface ProviderGuideDraftSnapshot {
  kind: "provider-guide";
  provider: ProviderId;
  email: string;
  accountName: string;
  userEditedName: boolean;
  detectedMx: [string, string] | null;
  secret: string;
  imapHost: string;
  imapPort: number;
  smtpHost: string;
  smtpPort: number;
}

export interface ManualImapDraftSnapshot {
  kind: "manual-imap";
  form: ManualImapFormState;
  detectedProvider: ProviderId;
  detectedMx: [string, string] | null;
  userEditedName: boolean;
  pinCert: boolean;
  detectedCert: string;
}

export type ConnectDraftSnapshot =
  ProviderGuideDraftSnapshot | ManualImapDraftSnapshot;

export interface AccountConnectTask {
  id: string;
  source: ConnectTaskSource;
  provider: ProviderId;
  accountName: string;
  email: string;
  accountId?: string;
  phase: ConnectTaskPhase;
  handshakeStepIndex: number;
  stageText?: string;
  syncCurrent: number;
  syncTotal: number;
  errorMessage?: string;
  report?: ConnectionTestReport | null;
  draft?: ConnectDraftSnapshot;
  syncStartedAt?: number;
  completedAt?: number;
  exiting?: boolean;
  pausedAutoDismiss?: boolean;
}

export function normalizeConnectEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function cloneDraftSnapshot(
  draft: ConnectDraftSnapshot,
): ConnectDraftSnapshot {
  if (draft.kind === "provider-guide") {
    return {
      ...draft,
      detectedMx: draft.detectedMx ? [...draft.detectedMx] : null,
    };
  }
  return {
    ...draft,
    form: { ...draft.form },
    detectedMx: draft.detectedMx ? [...draft.detectedMx] : null,
  };
}

export function wipeDraftSecretInPlace(draft?: ConnectDraftSnapshot): void {
  if (!draft) return;
  if (draft.kind === "provider-guide") {
    draft.secret = "";
  } else {
    draft.form.password = "";
  }
}

export function extractProbeErrorMessage(
  report: ConnectionTestReport,
  fallback = "",
): string {
  const failed = (report.steps ?? []).find((s) => !s.ok);
  const msg =
    failed?.suggestion || failed?.detail || report.summary || fallback;
  return msg.trim();
}

export function applyUntrustedCertToDraft(
  draft: ConnectDraftSnapshot | undefined,
  report: ConnectionTestReport,
): ConnectDraftSnapshot | undefined {
  if (!draft) return undefined;
  const next = cloneDraftSnapshot(draft);
  if (next.kind === "manual-imap" && report.untrustedCertSha256) {
    next.detectedCert = report.untrustedCertSha256;
  }
  return next;
}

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
  if (task.phase !== "syncing" || task.exiting || !task.accountId) return task;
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
