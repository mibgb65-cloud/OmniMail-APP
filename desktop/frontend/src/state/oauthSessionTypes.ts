import { getCurrentLanguage } from "../i18n/index.ts";
import { parseBackendError } from "../services/errorParser.ts";
import type { OAuthProxyOptions } from "../services/accountProxyApi.ts";
import type {
  AccountOAuthProgressEvent,
  ConnectionTestReport,
  OAuthActionKind,
  OAuthFailurePhase,
} from "../services/oauthEvents.ts";
import type { ProviderId } from "../types/account.ts";
import { resolveConciseProviderLabel } from "../utils/accountDisplay.ts";
import type { ConnectControllerDeps } from "./accountConnectRunner.ts";
import type {
  AccountConnectTask,
  OAuthFailureSnapshot,
} from "./accountConnectTasks.ts";

export type OAuthUiStage = "waiting" | "verifying" | "incomplete";
export interface OAuthFlowMeta {
  mailboxHint?: string;
  options?: OAuthProxyOptions;
}

export interface OAuthSessionState {
  activeFlowId: string;
  provider: ProviderId | null;
  authUrl: string;
  stage: OAuthUiStage;
  verifyingEmail: string;
  failurePhase?: OAuthFailurePhase;
  actionKind?: OAuthActionKind;
  errorCode?: string;
  errorMessage: string;
  report: ConnectionTestReport | null;
}

export const IDLE_OAUTH_SESSION: OAuthSessionState = {
  activeFlowId: "",
  provider: null,
  authUrl: "",
  stage: "waiting",
  verifyingEmail: "",
  errorMessage: "",
  report: null,
};

export interface OAuthBridgeHost {
  getEpoch: () => number;
  getDeps: () => ConnectControllerDeps;
  getTasks: () => AccountConnectTask[];
  setTasks: (next: AccountConnectTask[]) => void;
  purgeTaskNoEmit: (id: string) => void;
  startStepTimer: (id: string) => void;
  clearStepTimer: (id: string) => void;
  emit: () => void;
}

export function buildStartErrorSession(
  provider: ProviderId,
  err: unknown,
): OAuthSessionState {
  const parsed = parseBackendError(err);
  const raw = `${String(err)} ${parsed.message}`;
  const isClientIdCfg = /client\s*id/i.test(raw);
  const isProxyErr =
    parsed.code === "ERR_PROXY_UNREACHABLE" ||
    /ERR_PROXY_UNREACHABLE/i.test(raw);
  return {
    ...IDLE_OAUTH_SESSION,
    provider,
    stage: "incomplete",
    failurePhase: isClientIdCfg ? "config" : "browser_auth",
    actionKind: isClientIdCfg
      ? "configure_client_id"
      : isProxyErr
        ? "configure_proxy"
        : "",
    errorCode: parsed.code,
    errorMessage: parsed.message,
  };
}

export function dismissOAuthActiveModal(
  deps: ConnectControllerDeps,
  onlyFresh = false,
): void {
  const ov = deps.getOverlay?.();
  if (!ov || (ov.type === "oauth-flow" && (!onlyFresh || !ov.restoreTaskId))) {
    deps.setOverlay({ type: "none" });
    if (deps.getScreen?.() === "onboarding") deps.setScreen?.("mail");
  }
}

export function resolveOAuthProgressIdentity(
  ev: AccountOAuthProgressEvent,
  sessionProvider: ProviderId | null,
  existing?: AccountConnectTask,
  meta?: OAuthFlowMeta,
) {
  const provider = (ev.provider || sessionProvider || "gmail") as ProviderId;
  const email =
    ev.email?.trim() || existing?.email || meta?.mailboxHint?.trim() || "";
  const name =
    ev.displayName?.trim() ||
    existing?.accountName ||
    resolveConciseProviderLabel(provider, email, getCurrentLanguage());
  return { provider, email, name };
}

export function attachOAuthFlowMeta(
  draft: OAuthFailureSnapshot,
  meta?: OAuthFlowMeta,
): OAuthFailureSnapshot {
  if (meta?.options) {
    if (meta.options.accountId) draft.accountId = meta.options.accountId;
    if (meta.options.proxy) draft.proxy = meta.options.proxy;
  }
  return draft;
}

export function shouldRouteOAuthFailureToDock(
  deps: ConnectControllerDeps,
  existing?: AccountConnectTask,
): boolean {
  const ov = deps.getOverlay?.();
  return Boolean(existing || !(ov?.type === "oauth-flow" && !ov.restoreTaskId));
}

export function buildIncompleteSessionFromDraft(
  provider: ProviderId,
  authUrl: string,
  draft: OAuthFailureSnapshot,
): OAuthSessionState {
  return {
    ...IDLE_OAUTH_SESSION,
    provider,
    authUrl,
    stage: "incomplete",
    verifyingEmail: draft.email,
    failurePhase: draft.failurePhase,
    actionKind: draft.actionKind,
    errorCode: draft.errorCode,
    errorMessage: draft.errorMessage,
    report: draft.report ?? null,
  };
}
