import { getCurrentLanguage, t as translateNow } from "../i18n/index.ts";
import type { AccountOAuthResultEvent } from "../services/oauthEvents.ts";
import type { ProviderId } from "../types/account.ts";
import { resolveConciseProviderLabel } from "../utils/accountDisplay.ts";
import { buildOAuthSyncTask } from "./accountConnectHelpers.ts";
import {
  extractProbeErrorMessage,
  type AccountConnectTask,
  type OAuthFailureSnapshot,
} from "./accountConnectTasks.ts";
import type { OAuthBridgeHost } from "./oauthSessionTypes.ts";

export function upsertOAuthTestingTask(
  host: OAuthBridgeHost,
  flowId: string,
  provider: ProviderId,
  accountName: string,
  email: string,
): void {
  const existing = host
    .getTasks()
    .find((t) => !t.exiting && t.oauthFlowId === flowId);
  if (existing) {
    host.setTasks(
      host
        .getTasks()
        .map((t) =>
          t.id === existing.id
            ? { ...t, provider, accountName, email: email || t.email }
            : t,
        ),
    );
    return;
  }
  host.getTasks().forEach((t) => {
    if (
      t.phase === "connect-failed" &&
      t.source === "oauth" &&
      t.provider === provider
    ) {
      host.purgeTaskNoEmit(t.id);
    }
  });
  const taskId = `oauth-${flowId}`;
  host.setTasks([
    ...host.getTasks(),
    {
      id: taskId,
      oauthFlowId: flowId,
      source: "oauth",
      provider,
      accountName,
      email,
      phase: "testing",
      handshakeStepIndex: 0,
      syncCurrent: 0,
      syncTotal: 0,
    },
  ]);
  host.startStepTimer(taskId);
}

export function applyOAuthSuccessTask(
  host: OAuthBridgeHost,
  flowId: string,
  provider: ProviderId,
  acc: { id: string; name: string; email: string },
  existing?: AccountConnectTask,
): void {
  if (existing) {
    host.setTasks(
      host.getTasks().map((t) =>
        t.id === existing.id
          ? {
              ...t,
              accountId: acc.id,
              accountName: acc.name || t.accountName,
              email: acc.email || t.email,
              phase: "syncing",
              handshakeStepIndex: 3,
              draft: undefined,
              report: null,
              errorMessage: undefined,
              syncStartedAt: Date.now(),
            }
          : t,
      ),
    );
    return;
  }
  if (!host.getTasks().some((t) => !t.exiting && t.accountId === acc.id)) {
    host.setTasks([
      ...host.getTasks(),
      buildOAuthSyncTask(`oauth-${flowId}`, {
        oauthFlowId: flowId,
        accountId: acc.id,
        provider,
        accountName: acc.name,
        email: acc.email,
      }),
    ]);
  }
}

export function buildOAuthFailureSnapshot(
  ev: AccountOAuthResultEvent,
  provider: ProviderId,
  sessionEmail: string,
  existing: AccountConnectTask | undefined,
  fallbackText: string,
): OAuthFailureSnapshot {
  const report = ev.report ?? null;
  const email = ev.email?.trim() || existing?.email || sessionEmail || "";
  const accountName =
    ev.displayName?.trim() ||
    existing?.accountName ||
    resolveConciseProviderLabel(provider, email, getCurrentLanguage());
  const errorMessage =
    ev.errorMessage?.trim() ||
    (report
      ? extractProbeErrorMessage(report, fallbackText)
      : translateNow("onboarding.oauthCancelledFallback"));
  return {
    kind: "oauth",
    provider,
    email,
    accountName,
    failurePhase: ev.failurePhase || "browser_auth",
    actionKind: ev.actionKind || "",
    errorCode: ev.errorCode,
    errorMessage,
    report,
  };
}

export function applyOAuthFailedTask(
  host: OAuthBridgeHost,
  flowId: string,
  draft: OAuthFailureSnapshot,
  existing?: AccountConnectTask,
): void {
  const failedIdx = (draft.report?.steps ?? []).findIndex((s) => !s.ok);
  if (existing) {
    host.setTasks(
      host.getTasks().map((t) =>
        t.id === existing.id
          ? {
              ...t,
              email: draft.email,
              accountName: draft.accountName,
              phase: "connect-failed",
              handshakeStepIndex:
                failedIdx >= 0 ? failedIdx : t.handshakeStepIndex,
              report: draft.report ?? null,
              errorMessage: draft.errorMessage,
              draft,
            }
          : t,
      ),
    );
    return;
  }
  host.setTasks([
    ...host.getTasks(),
    {
      id: `oauth-${flowId}`,
      oauthFlowId: flowId,
      source: "oauth",
      provider: draft.provider,
      accountName: draft.accountName,
      email: draft.email,
      phase: "connect-failed",
      handshakeStepIndex: failedIdx >= 0 ? failedIdx : 0,
      syncCurrent: 0,
      syncTotal: 0,
      report: draft.report ?? null,
      errorMessage: draft.errorMessage,
      draft,
    },
  ]);
}
