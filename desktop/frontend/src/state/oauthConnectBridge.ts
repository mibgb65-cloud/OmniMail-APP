import { getCurrentLanguage } from "../i18n/index.ts";
import type {
  AccountOAuthProgressEvent,
  AccountOAuthResultEvent,
} from "../services/oauthEvents.ts";
import type { ProviderId } from "../types/account.ts";
import { resolveConciseProviderLabel } from "../utils/accountDisplay.ts";
import {
  applyOAuthFailedTask,
  applyOAuthSuccessTask,
  buildOAuthFailureSnapshot,
  upsertOAuthTestingTask,
} from "./oauthConnectTaskTransitions.ts";
import {
  buildIncompleteSessionFromDraft,
  buildStartErrorSession,
  IDLE_OAUTH_SESSION,
  type OAuthBridgeHost,
  type OAuthSessionState,
  type OAuthUiStage,
} from "./oauthSessionTypes.ts";

export { IDLE_OAUTH_SESSION, type OAuthSessionState, type OAuthUiStage };

export function createOAuthConnectBridge(host: OAuthBridgeHost) {
  let session: OAuthSessionState = { ...IDLE_OAUTH_SESSION };
  let startSeq = 0;
  let inFlightProvider: ProviderId | null = null;
  const cancelledIds = new Set<string>();
  const finishedIds = new Set<string>();

  const isIgnored = (flowId?: string) =>
    !flowId || cancelledIds.has(flowId) || finishedIds.has(flowId);
  const findFlowTask = (flowId: string) =>
    host.getTasks().find((t) => !t.exiting && t.oauthFlowId === flowId);
  const dismissActiveModal = (onlyFresh = false) => {
    const deps = host.getDeps();
    const ov = deps.getOverlay?.();
    if (
      !ov ||
      (ov.type === "oauth-flow" && (!onlyFresh || !ov.restoreTaskId))
    ) {
      deps.setOverlay({ type: "none" });
      if (deps.getScreen?.() === "onboarding") deps.setScreen?.("mail");
    }
  };

  return {
    getSession: () => session,
    ensureSession(
      provider: ProviderId,
      forceRestart = false,
      mailboxHint?: string,
    ): void {
      if (
        !forceRestart &&
        session.provider === provider &&
        (session.stage !== "waiting" ||
          Boolean(session.activeFlowId) ||
          inFlightProvider === provider)
      ) {
        return;
      }
      if (session.activeFlowId && session.stage === "waiting") {
        cancelledIds.add(session.activeFlowId);
        void host.getDeps().cancelOAuthFlow?.(session.activeFlowId);
      }
      const mySeq = ++startSeq;
      const myEpoch = host.getEpoch();
      inFlightProvider = provider;
      session = { ...IDLE_OAUTH_SESSION, provider, stage: "waiting" };
      host.emit();

      const startFn = host.getDeps().startOAuthFlow;
      if (!startFn) return;
      void startFn(provider, mailboxHint)
        .then((res) => {
          if (myEpoch !== host.getEpoch() || mySeq !== startSeq) {
            cancelledIds.add(res.flowId);
            void host.getDeps().cancelOAuthFlow?.(res.flowId);
            return;
          }
          inFlightProvider = null;
          if (!isIgnored(res.flowId)) {
            session = {
              ...session,
              activeFlowId: res.flowId,
              authUrl: res.authUrl,
            };
            host.emit();
          }
        })
        .catch((err) => {
          if (myEpoch !== host.getEpoch() || mySeq !== startSeq) return;
          inFlightProvider = null;
          session = buildStartErrorSession(provider, err);
          host.emit();
        });
    },
    cancelWaitingSession(): void {
      startSeq += 1;
      inFlightProvider = null;
      if (session.activeFlowId && session.stage === "waiting") {
        const fid = session.activeFlowId;
        cancelledIds.add(fid);
        session = { ...IDLE_OAUTH_SESSION };
        host.emit();
        void host.getDeps().cancelOAuthFlow?.(fid);
      } else if (session.stage === "incomplete") {
        session = { ...IDLE_OAUTH_SESSION };
        host.emit();
      }
    },
    handleProgress(ev: AccountOAuthProgressEvent): void {
      if (isIgnored(ev?.flowId)) return;
      if (ev.phase !== "exchanging" && ev.phase !== "verifying") return;
      const provider = (ev.provider ||
        session.provider ||
        "gmail") as ProviderId;
      const existing = findFlowTask(ev.flowId);
      const email = ev.email?.trim() || existing?.email || "";
      const name =
        ev.displayName?.trim() ||
        existing?.accountName ||
        resolveConciseProviderLabel(provider, email, getCurrentLanguage());
      upsertOAuthTestingTask(host, ev.flowId, provider, name, email);
      session = {
        ...session,
        activeFlowId: ev.flowId,
        provider,
        stage: "verifying",
        verifyingEmail: email || session.verifyingEmail,
        errorMessage: "",
      };
      host.emit();
      dismissActiveModal(true);
    },
    handleResult(ev: AccountOAuthResultEvent): void {
      if (isIgnored(ev?.flowId)) return;
      finishedIds.add(ev.flowId);
      inFlightProvider = null;
      const provider = (ev.provider ||
        ev.account?.provider ||
        session.provider ||
        "gmail") as ProviderId;
      const existing = findFlowTask(ev.flowId);
      if (existing) host.clearStepTimer(existing.id);

      if (ev.ok && ev.account) {
        session = { ...IDLE_OAUTH_SESSION };
        applyOAuthSuccessTask(host, ev.flowId, provider, ev.account, existing);
        host.emit();
        dismissActiveModal(false);
        void host.getDeps().refreshProfilesAndAccounts?.();
        if ("sendMode" in ev.account && ev.account.sendMode === "receive-only")
          host.getDeps().notifyOutlookReceiveOnly?.();
        return;
      }

      const fb = host.getDeps().getFailedFallbackText?.() ?? "";
      const draft = buildOAuthFailureSnapshot(
        ev,
        provider,
        session.verifyingEmail,
        existing,
        fb,
      );
      const ov = host.getDeps().getOverlay?.();
      if (existing || !(ov?.type === "oauth-flow" && !ov.restoreTaskId)) {
        session = { ...IDLE_OAUTH_SESSION };
        applyOAuthFailedTask(host, ev.flowId, draft, existing);
        host.emit();
        return;
      }
      session = buildIncompleteSessionFromDraft(
        provider,
        session.authUrl,
        draft,
      );
      host.emit();
    },
    reset(): void {
      startSeq += 1;
      inFlightProvider = null;
      if (session.activeFlowId) {
        cancelledIds.add(session.activeFlowId);
        void host.getDeps().cancelOAuthFlow?.(session.activeFlowId);
      }
      session = { ...IDLE_OAUTH_SESSION };
    },
  };
}
