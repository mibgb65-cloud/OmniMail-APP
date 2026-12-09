import { useEffect, useState } from "react";
import type { OAuthProxyOptions } from "../../services/accountProxyApi";
import { useApp } from "../../state/AppContext";
import type { OAuthUiStage } from "../../state/useAccountConnectStore";
import type { ProviderId } from "../../types/account";
import type { OverlayModal } from "../../types/ui";

export type { OAuthUiStage };

export function useOAuthFlowSession(
  provider: ProviderId,
  initialStage: "waiting" | "incomplete",
  restoreTaskId?: string,
  accountId?: string,
) {
  const { workspace, connectStore } = useApp();
  const { ensureOAuthSession } = connectStore;
  const [restartedFromRestore, setRestartedFromRestore] = useState(false);

  const restored = restoreTaskId
    ? connectStore.getTask(restoreTaskId)
    : undefined;
  const restoredDraft =
    restored?.draft?.kind === "oauth" ? restored.draft : undefined;
  const usingRestored = Boolean(restoredDraft && !restartedFromRestore);

  useEffect(() => {
    if (!accountId || restoreTaskId || initialStage === "incomplete") return;
    ensureOAuthSession(provider, false, undefined, { accountId });
  }, [accountId, ensureOAuthSession, initialStage, provider, restoreTaskId]);

  const sess =
    connectStore.oauthSession.provider === provider
      ? connectStore.oauthSession
      : null;

  const stage: OAuthUiStage = usingRestored
    ? "incomplete"
    : (sess?.stage ?? initialStage);
  const authUrl = usingRestored ? "" : (sess?.authUrl ?? "");
  const verifyingEmail = usingRestored
    ? restoredDraft?.email
    : sess?.verifyingEmail;
  const failurePhase = usingRestored
    ? restoredDraft?.failurePhase
    : sess?.failurePhase;
  const actionKind = usingRestored
    ? restoredDraft?.actionKind
    : sess?.actionKind;
  const errorMsg = usingRestored
    ? (restoredDraft?.errorMessage ?? "")
    : (sess?.errorMessage ?? "");
  const report = usingRestored
    ? (restoredDraft?.report ?? null)
    : (sess?.report ?? null);

  const leaveTo = (ov: OverlayModal) => {
    if (!usingRestored) connectStore.cancelWaitingOAuthSession();
    workspace.setOverlay(ov);
  };

  const triggerRetry = (mailboxHint?: string, options?: OAuthProxyOptions) => {
    setRestartedFromRestore(true);
    connectStore.ensureOAuthSession(provider, true, mailboxHint, options);
  };

  return {
    authUrl,
    stage,
    verifyingEmail,
    failurePhase,
    actionKind,
    errorMsg,
    report,
    leaveTo,
    triggerRetry,
    restoredDraft,
  };
}
