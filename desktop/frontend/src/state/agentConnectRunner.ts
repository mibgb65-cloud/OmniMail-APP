import { t as translateNow } from "../i18n/index.ts";
import { parseBackendError } from "../services/errorParser.ts";
import type { MuseLoginStage } from "../types/muse.ts";
import type { WorkBuddyMailboxStatus } from "../types/workbuddy.ts";
import type { ConnectControllerDeps } from "./accountConnectRunner.ts";
import type {
  AccountConnectTask,
  MuseDraftSnapshot,
  WorkBuddyDraftSnapshot,
} from "./accountConnectTasks.ts";

export interface StartWorkBuddyConnectPayload {
  replaceTaskId?: string;
  flowId: string;
  detectedEmail: string;
  accountName: string;
  mailboxStatus: WorkBuddyMailboxStatus;
}

export interface StartMuseConnectPayload {
  replaceTaskId?: string;
  loginStage: MuseLoginStage;
  verifiedEmail: string;
  accountName: string;
}

export interface AgentRunnerContext {
  taskId: string;
  myEpoch: number;
  getEpoch: () => number;
  isTaskActive: (id: string) => boolean;
  clearStepTimer: (id: string) => void;
  scheduleDone: (id: string) => void;
  updateTask: (
    id: string,
    fn: (t: AccountConnectTask) => AccountConnectTask,
  ) => void;
  getDeps: () => ConnectControllerDeps;
}

export async function runWorkBuddyConnectFlow(
  ctx: AgentRunnerContext,
  draft: WorkBuddyDraftSnapshot,
  resolvedName: string,
): Promise<void> {
  try {
    const connectFn = ctx.getDeps().connectWorkBuddy;
    if (!connectFn) throw new Error("[ERR_WB_GATEWAY_FAILED]");
    const connected = await connectFn(draft.flowId, resolvedName);
    if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId)) return;
    ctx.clearStepTimer(ctx.taskId);
    ctx.updateTask(ctx.taskId, (item) => ({
      ...item,
      accountId: connected.accountId,
      accountName: connected.accountName || resolvedName,
      email: connected.email || item.email,
      phase: "syncing",
      handshakeStepIndex: 3,
      stageText: translateNow("onboarding.connectDockWorkBuddySyncingTitle"),
      draft: undefined,
      errorMessage: undefined,
      syncStartedAt: Date.now(),
    }));
    const syncOk =
      (await ctx.getDeps().applyWorkBuddyConnected?.(connected)) ?? true;
    if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId)) return;
    finalizeAgentInitialSync(ctx, syncOk);
  } catch (err) {
    if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId)) return;
    ctx.clearStepTimer(ctx.taskId);
    const parsed = parseBackendError(err);
    ctx.updateTask(ctx.taskId, (item) => ({
      ...item,
      phase: "connect-failed",
      errorMessage: parsed.message,
      draft: {
        ...draft,
        errorCode: parsed.code,
        errorMessage: parsed.message,
      },
    }));
  }
}

export async function runMuseConnectFlow(
  ctx: AgentRunnerContext,
  draft: MuseDraftSnapshot,
  resolvedName: string,
): Promise<void> {
  let currentEmail = draft.verifiedEmail.trim();
  let currentStage: MuseLoginStage = draft.loginStage;
  try {
    const deps = ctx.getDeps();
    if (!currentEmail) {
      if (!deps.verifyMuse) throw new Error("[ERR_MUSE_GATEWAY_FAILED]");
      const verified = await deps.verifyMuse();
      if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId))
        return;
      currentEmail = verified.email.trim();
      currentStage = "verified";
      ctx.updateTask(ctx.taskId, (item) => ({
        ...item,
        email: currentEmail || item.email,
      }));
    }
    const confirmFn = ctx.getDeps().confirmMuse;
    if (!confirmFn) throw new Error("[ERR_MUSE_GATEWAY_FAILED]");
    const bound = await confirmFn(resolvedName);
    if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId)) return;
    ctx.clearStepTimer(ctx.taskId);
    ctx.updateTask(ctx.taskId, (item) => ({
      ...item,
      accountId: "muse-active",
      accountName: bound.accountName || resolvedName,
      email: bound.verifiedEmail || currentEmail || item.email,
      phase: "syncing",
      handshakeStepIndex: 3,
      stageText: translateNow("onboarding.connectDockMuseSyncingTitle"),
      draft: undefined,
      errorMessage: undefined,
      syncStartedAt: Date.now(),
    }));
    const syncOk = (await ctx.getDeps().applyMuseConnected?.(bound)) ?? true;
    if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId)) return;
    finalizeAgentInitialSync(ctx, syncOk);
  } catch (err) {
    if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId)) return;
    ctx.clearStepTimer(ctx.taskId);
    const parsed = parseBackendError(err);
    ctx.updateTask(ctx.taskId, (item) => ({
      ...item,
      email: currentEmail || item.email,
      phase: "connect-failed",
      errorMessage: parsed.message,
      draft: {
        kind: "muse",
        loginStage: currentStage,
        verifiedEmail: currentEmail,
        accountName: draft.accountName,
        errorCode: parsed.code,
        errorMessage: parsed.message,
      },
    }));
  }
}

export async function runAgentSyncRetry(
  ctx: AgentRunnerContext,
  source: "workbuddy" | "muse",
): Promise<void> {
  const retryFn =
    source === "workbuddy"
      ? ctx.getDeps().retryWorkBuddySync
      : ctx.getDeps().retryMuseSync;
  const ok = retryFn ? await retryFn().catch(() => false) : false;
  if (ctx.myEpoch !== ctx.getEpoch() || !ctx.isTaskActive(ctx.taskId)) return;
  finalizeAgentInitialSync(ctx, ok);
}

function finalizeAgentInitialSync(
  ctx: AgentRunnerContext,
  syncOk: boolean,
): void {
  if (syncOk) {
    ctx.updateTask(ctx.taskId, (item) => ({
      ...item,
      phase: "done",
      completedAt: Date.now(),
      pausedAutoDismiss: false,
    }));
    ctx.scheduleDone(ctx.taskId);
    return;
  }
  ctx.updateTask(ctx.taskId, (item) => ({
    ...item,
    phase: "sync-issue",
    errorMessage: translateNow("onboarding.connectDockIssueFallback"),
  }));
}
