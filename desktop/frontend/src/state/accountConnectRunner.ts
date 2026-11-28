import type {
  ConnectRequest,
  ConnectionTestReport,
} from "../services/backendClient.ts";
import { parseBackendError } from "../services/errorParser.ts";
import type { EmailAccount } from "../types/account.ts";
import type { OverlayModal } from "../types/ui.ts";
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
    const created = await p
      .getDeps()
      .addAccount({ ...p.reqCopy, skipProbe: true });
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
