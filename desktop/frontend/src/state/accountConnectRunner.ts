import type {
  ConnectRequest,
  ConnectionTestReport,
  FlowStartResult,
} from "../services/backendClient.ts";
import { parseBackendError } from "../services/errorParser.ts";
import type { OAuthProxyOptions } from "../services/accountProxyApi.ts";
import type { EmailAccount, ProviderId } from "../types/account.ts";
import type { MuseStatus } from "../types/muse.ts";
import type { OverlayModal, WorkspaceScreen } from "../types/ui.ts";
import type { WorkBuddyAccount } from "../types/workbuddy.ts";
import {
  applyUntrustedCertToDraft,
  extractProbeErrorMessage,
  wipeDraftSecretInPlace,
  type AccountConnectTask,
  type ConnectDraftSnapshot,
} from "./accountConnectTasks.ts";

export interface ConnectControllerDeps {
  testConnection: (req: ConnectRequest) => Promise<ConnectionTestReport>;
  addAccount: (req: ConnectRequest) => Promise<EmailAccount>;
  onAccountCreated: (created: EmailAccount) => Promise<void> | void;
  setOverlay: (ov: OverlayModal) => void;
  triggerSyncAccount: (accountId: string) => void;
  getFailedFallbackText?: () => string;
  getOverlay?: () => OverlayModal;
  getScreen?: () => WorkspaceScreen;
  setScreen?: (next: WorkspaceScreen) => void;
  refreshProfilesAndAccounts?: () => Promise<unknown>;
  notifyOutlookReceiveOnly?: () => void;
  startOAuthFlow?: (
    provider: ProviderId,
    mailboxHint?: string,
    options?: OAuthProxyOptions,
  ) => Promise<FlowStartResult>;
  cancelOAuthFlow?: (flowId: string) => Promise<void>;
  connectWorkBuddy?: (
    flowId: string,
    name: string,
  ) => Promise<WorkBuddyAccount>;
  applyWorkBuddyConnected?: (acc: WorkBuddyAccount) => Promise<boolean>;
  retryWorkBuddySync?: () => Promise<boolean>;
  verifyMuse?: () => Promise<{ email: string }>;
  confirmMuse?: (name: string) => Promise<MuseStatus>;
  applyMuseConnected?: (status: MuseStatus) => Promise<boolean>;
  retryMuseSync?: () => Promise<boolean>;
}

export interface StartCredentialConnectPayload {
  replaceTaskId?: string;
  draft: ConnectDraftSnapshot;
  req: ConnectRequest;
  accountName: string;
}

export interface CredentialRunnerParams {
  taskId: string;
  myEpoch: number;
  getEpoch: () => number;
  isTaskActive: (id: string) => boolean;
  clearStepTimer: (id: string) => void;
  updateTask: (
    id: string,
    fn: (t: AccountConnectTask) => AccountConnectTask,
  ) => void;
  draftCopy: ConnectDraftSnapshot;
  reqCopy: ConnectRequest;
  getDeps: () => ConnectControllerDeps;
}

export async function runCredentialConnectFlow(
  p: CredentialRunnerParams,
): Promise<void> {
  try {
    const probe = await p.getDeps().testConnection(p.reqCopy);
    if (p.myEpoch !== p.getEpoch() || !p.isTaskActive(p.taskId)) {
      wipeDraftSecretInPlace(p.draftCopy);
      return;
    }
    p.clearStepTimer(p.taskId);
    if (!probe.ok) {
      const failedIdx = (probe.steps ?? []).findIndex((s) => !s.ok);
      p.updateTask(p.taskId, (t) => ({
        ...t,
        phase: "connect-failed",
        handshakeStepIndex: failedIdx >= 0 ? failedIdx : t.handshakeStepIndex,
        report: probe,
        errorMessage: extractProbeErrorMessage(
          probe,
          p.getDeps().getFailedFallbackText?.() ?? "",
        ),
        draft: applyUntrustedCertToDraft(t.draft, probe),
      }));
      return;
    }
    const created = await p.getDeps().addAccount({
      ...p.reqCopy,
      smtpPort: probe.resolvedSmtpPort || p.reqCopy.smtpPort,
      smtpSecurity: probe.resolvedSmtpSecurity || p.reqCopy.smtpSecurity,
      skipProbe: true,
    });
    wipeDraftSecretInPlace(p.draftCopy);
    if (p.myEpoch !== p.getEpoch() || !p.isTaskActive(p.taskId)) {
      return;
    }
    p.updateTask(p.taskId, (t) => ({
      ...t,
      accountId: created.id,
      accountName: created.name || t.accountName,
      email: created.email || t.email,
      phase: "syncing",
      handshakeStepIndex: 3,
      draft: undefined,
      report: null,
      errorMessage: undefined,
      syncStartedAt: Date.now(),
    }));
    await p.getDeps().onAccountCreated(created);
  } catch (err) {
    if (p.myEpoch !== p.getEpoch() || !p.isTaskActive(p.taskId)) {
      wipeDraftSecretInPlace(p.draftCopy);
      return;
    }
    p.clearStepTimer(p.taskId);
    p.updateTask(p.taskId, (t) => ({
      ...t,
      phase: "connect-failed",
      errorMessage: parseBackendError(err).message,
    }));
  } finally {
    p.reqCopy.secret = "";
  }
}
