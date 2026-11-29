import { parseBackendError } from "../services/errorParser.ts";
import type {
  ConnectionTestReport,
  OAuthActionKind,
  OAuthFailurePhase,
} from "../services/oauthEvents.ts";
import type { ProviderId } from "../types/account.ts";
import type { ConnectControllerDeps } from "./accountConnectRunner.ts";
import type {
  AccountConnectTask,
  OAuthFailureSnapshot,
} from "./accountConnectTasks.ts";

export type OAuthUiStage = "waiting" | "verifying" | "incomplete";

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
  const isCfg =
    parsed.code === "ERR_INVALID_INPUT" ||
    /ERR_INVALID_INPUT|client\s*id/i.test(`${String(err)} ${parsed.message}`);
  return {
    ...IDLE_OAUTH_SESSION,
    provider,
    stage: "incomplete",
    failurePhase: isCfg ? "config" : "browser_auth",
    actionKind: isCfg ? "configure_client_id" : "",
    errorCode: parsed.code,
    errorMessage: parsed.message,
  };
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
