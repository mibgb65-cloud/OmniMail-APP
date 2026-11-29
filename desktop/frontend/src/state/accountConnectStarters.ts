import { t as translateNow } from "../i18n/index.ts";
import type { ConnectRequest } from "../services/backendClient.ts";
import type { ProviderId } from "../types/account.ts";
import {
  buildOAuthSyncTask,
  buildTestingTask,
  findInFlightByEmail,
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
  type ConnectDraftSnapshot,
} from "./accountConnectTasks.ts";
import {
  runMuseConnectFlow,
  runWorkBuddyConnectFlow,
  type AgentRunnerContext,
  type StartMuseConnectPayload,
  type StartWorkBuddyConnectPayload,
} from "./agentConnectRunner.ts";

export interface ConnectStarterHost {
  nextTaskId: (prefix: string) => string;
  getEpoch: () => number;
  getDeps: () => ConnectControllerDeps;
  getTasks: () => AccountConnectTask[];
  setTasks: (next: AccountConnectTask[]) => void;
  restoredById: Map<string, AccountConnectTask>;
  purgeTaskNoEmit: (id: string) => void;
  startStepTimer: (id: string) => void;
  clearStepTimer: (id: string) => void;
  updateTask: (
    id: string,
    fn: (t: AccountConnectTask) => AccountConnectTask,
  ) => void;
  emit: () => void;
  makeAgentCtx: (taskId: string, myEpoch: number) => AgentRunnerContext;
}

function enqueueTestingTask(
  host: ConnectStarterHost,
  prefix: string,
  email: string,
  accountName: string,
  draft: ConnectDraftSnapshot,
  replaceTaskId?: string,
): { taskId: string; myEpoch: number; draftCopy: ConnectDraftSnapshot } {
  if (replaceTaskId) {
    wipeDraftSecretInPlace(host.restoredById.get(replaceTaskId)?.draft);
    host.restoredById.delete(replaceTaskId);
    host.purgeTaskNoEmit(replaceTaskId);
  }
  const norm = normalizeConnectEmail(email);
  host.getTasks().forEach((t) => {
    if (
      t.phase === "connect-failed" &&
      ((norm && normalizeConnectEmail(t.email) === norm) ||
        (!norm && t.source === draft.kind))
    ) {
      host.purgeTaskNoEmit(t.id);
    }
  });
  const taskId = host.nextTaskId(prefix);
  const myEpoch = host.getEpoch();
  const draftCopy = cloneDraftSnapshot(draft);
  host.setTasks([
    ...host.getTasks(),
    buildTestingTask(taskId, accountName, email, draftCopy),
  ]);
  host.emit();
  host.startStepTimer(taskId);
  return { taskId, myEpoch, draftCopy };
}

export function createConnectStarters(host: ConnectStarterHost) {
  return {
    startCredentialConnect(p: StartCredentialConnectPayload): string {
      const active = findInFlightByEmail(
        host.getTasks(),
        p.req.email,
        p.replaceTaskId,
      );
      if (active) return active.id;
      const { taskId, myEpoch, draftCopy } = enqueueTestingTask(
        host,
        "conn",
        p.req.email,
        p.accountName,
        p.draft,
        p.replaceTaskId,
      );
      const reqCopy: ConnectRequest = { ...p.req };
      void runCredentialConnectFlow({
        taskId,
        myEpoch,
        getEpoch: host.getEpoch,
        isTaskActive: (id) =>
          host.getTasks().some((t) => t.id === id && !t.exiting),
        clearStepTimer: host.clearStepTimer,
        updateTask: host.updateTask,
        draftCopy,
        reqCopy,
        getDeps: host.getDeps,
      });
      return taskId;
    },
    startWorkBuddyConnect(p: StartWorkBuddyConnectPayload): string {
      const active = findInFlightByEmail(
        host.getTasks(),
        p.detectedEmail,
        p.replaceTaskId,
      );
      if (active) return active.id;
      const resolvedName =
        p.accountName.trim() || translateNow("workbuddy.defaultAccountName");
      const draft = {
        kind: "workbuddy" as const,
        flowId: p.flowId,
        detectedEmail: p.detectedEmail.trim(),
        accountName: p.accountName,
        mailboxStatus: p.mailboxStatus,
      };
      const { taskId, myEpoch } = enqueueTestingTask(
        host,
        "wb",
        p.detectedEmail,
        resolvedName,
        draft,
        p.replaceTaskId,
      );
      void runWorkBuddyConnectFlow(
        host.makeAgentCtx(taskId, myEpoch),
        draft,
        resolvedName,
      );
      return taskId;
    },
    startMuseConnect(p: StartMuseConnectPayload): string {
      const dup = host
        .getTasks()
        .find(
          (t) =>
            !t.exiting &&
            t.id !== p.replaceTaskId &&
            t.source === "muse" &&
            (t.phase === "testing" || t.phase === "syncing"),
        );
      if (dup) return dup.id;
      const resolvedName = p.accountName.trim() || "Muse";
      const draft = {
        kind: "muse" as const,
        loginStage: p.loginStage,
        verifiedEmail: p.verifiedEmail.trim(),
        accountName: p.accountName,
      };
      const { taskId, myEpoch } = enqueueTestingTask(
        host,
        "muse",
        p.verifiedEmail,
        resolvedName,
        draft,
        p.replaceTaskId,
      );
      void runMuseConnectFlow(
        host.makeAgentCtx(taskId, myEpoch),
        draft,
        resolvedName,
      );
      return taskId;
    },
    trackOAuthInitialSync(p: {
      accountId: string;
      provider: ProviderId;
      accountName: string;
      email: string;
    }): string {
      const dup = host
        .getTasks()
        .find((t) => !t.exiting && t.accountId === p.accountId);
      if (dup) return dup.id;
      const id = host.nextTaskId("oauth");
      host.setTasks([...host.getTasks(), buildOAuthSyncTask(id, p)]);
      host.emit();
      return id;
    },
  };
}
