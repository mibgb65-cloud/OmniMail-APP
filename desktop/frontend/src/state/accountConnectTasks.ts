import type { ManualImapFormState } from "../components/onboarding/ManualImapFields.tsx";
import type {
  ConnectionTestReport,
  OAuthActionKind,
  OAuthFailurePhase,
} from "../services/backendClient.ts";
import type { ProviderId } from "../types/account.ts";
import type { AccountProxy } from "../services/accountProxyApi";
import type { MuseLoginStage } from "../types/muse.ts";
import type { WorkBuddyMailboxStatus } from "../types/workbuddy.ts";

export const HANDSHAKE_STEP_INTERVAL_MS = 310;
export const DONE_AUTO_DISMISS_MS = 3500;
export const TASK_EXIT_MS = 180;
export const MAX_VISIBLE_DOCK_CARDS = 3;

export type ConnectTaskSource =
  "provider-guide" | "manual-imap" | "oauth" | "workbuddy" | "muse";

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
  proxy?: AccountProxy;
  imapHost: string;
  imapPort: number;
  smtpHost: string;
  smtpPort: number;
  jmap?: {
    authMode: "token" | "basic";
    sessionUrl: string;
    username: string;
    certFingerprint?: string;
  };
}

export interface ManualImapDraftSnapshot {
  kind: "manual-imap";
  form: ManualImapFormState;
  detectedProvider: ProviderId;
  detectedMx: [string, string] | null;
  userEditedName: boolean;
  pinCert: boolean;
  detectedCert: string;
  proxy?: AccountProxy;
}

export interface OAuthFailureSnapshot {
  kind: "oauth";
  provider: ProviderId;
  email: string;
  accountName: string;
  failurePhase: OAuthFailurePhase;
  actionKind?: OAuthActionKind;
  errorCode?: string;
  errorMessage: string;
  proxy?: AccountProxy;
  accountId?: string;
  report?: ConnectionTestReport | null;
}

export interface WorkBuddyDraftSnapshot {
  kind: "workbuddy";
  flowId: string;
  detectedEmail: string;
  accountName: string;
  mailboxStatus: WorkBuddyMailboxStatus;
  errorCode?: string;
  errorMessage?: string;
}

export interface MuseDraftSnapshot {
  kind: "muse";
  loginStage: MuseLoginStage;
  verifiedEmail: string;
  accountName: string;
  errorCode?: string;
  errorMessage?: string;
}

export type ConnectDraftSnapshot =
  | ProviderGuideDraftSnapshot
  | ManualImapDraftSnapshot
  | OAuthFailureSnapshot
  | WorkBuddyDraftSnapshot
  | MuseDraftSnapshot;

export interface AccountConnectTask {
  id: string;
  oauthFlowId?: string;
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
  switch (draft.kind) {
    case "provider-guide":
      return {
        ...draft,
        detectedMx: draft.detectedMx ? [...draft.detectedMx] : null,
      };
    case "manual-imap":
      return {
        ...draft,
        form: { ...draft.form },
        detectedMx: draft.detectedMx ? [...draft.detectedMx] : null,
      };
    case "oauth":
      return {
        ...draft,
        report: draft.report
          ? {
              ...draft.report,
              steps: draft.report.steps ? [...draft.report.steps] : [],
            }
          : draft.report,
      };
    case "workbuddy":
    case "muse":
      return { ...draft };
  }
}

export function wipeDraftSecretInPlace(draft?: ConnectDraftSnapshot): void {
  if (!draft) return;
  if (draft.kind === "provider-guide") {
    draft.secret = "";
  } else if (draft.kind === "manual-imap") {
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
