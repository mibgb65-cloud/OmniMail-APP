import { Events } from "@wailsio/runtime";
import { useEffect, useRef, useState } from "react";
import { t as translateNow } from "../../i18n";
import { accountApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import type { ProviderId } from "../../types/account";
import type { OverlayModal } from "../../types/ui";

export type OAuthUiStage = "waiting" | "verifying" | "incomplete";

interface OAuthProgressEventData {
  flowId?: string;
  phase?: string;
  email?: string;
}

interface OAuthResultEventData {
  flowId?: string;
  ok?: boolean;
  account?: { id: string; name: string; email: string };
  errorMessage?: string;
}

export function useOAuthFlowSession(
  provider: ProviderId,
  initialStage: "waiting" | "incomplete",
) {
  const { workspace, connectStore } = useApp();
  const latestRef = useRef({
    workspace,
    trackOAuthInitialSync: connectStore.trackOAuthInitialSync,
  });
  useEffect(() => {
    latestRef.current = {
      workspace,
      trackOAuthInitialSync: connectStore.trackOAuthInitialSync,
    };
  });

  const unmountedRef = useRef(false);
  const completedRef = useRef(false);
  const prevProviderRef = useRef<ProviderId>(provider);
  useEffect(() => {
    unmountedRef.current = false;
    return () => {
      unmountedRef.current = true;
    };
  }, []);

  const [flowId, setFlowId] = useState("");
  const [authUrl, setAuthUrl] = useState("");
  const [stage, setStage] = useState<OAuthUiStage>(initialStage);
  const [verifyingEmail, setVerifyingEmail] = useState("");
  const [errorMsg, setErrorMsg] = useState("");
  const [retryTick, setRetryTick] = useState(0);

  useEffect(() => {
    if (prevProviderRef.current !== provider) {
      prevProviderRef.current = provider;
      completedRef.current = false;
    }
    if (completedRef.current) return;

    let activeFlow = "";
    let finished = false;
    let effectActive = true;
    const isStale = () =>
      !effectActive || unmountedRef.current || completedRef.current;

    const startTimer = window.setTimeout(() => {
      if (isStale()) return;
      void accountApi
        .startOAuthFlow(provider)
        .then((res) => {
          if (isStale()) {
            void accountApi.cancelOAuthFlow(res.flowId);
            return;
          }
          activeFlow = res.flowId;
          setFlowId(res.flowId);
          setAuthUrl(res.authUrl);
          setVerifyingEmail("");
          setStage((prev) => (prev === "verifying" ? "verifying" : "waiting"));
          setErrorMsg("");
        })
        .catch((err) => {
          if (isStale()) return;
          setStage("incomplete");
          setErrorMsg(parseBackendError(err).message);
        });
    }, 20);

    let offProgress: () => void = () => {};
    let offResult: () => void = () => {};
    if (isWailsDesktop()) {
      offProgress = Events.On("omnimail:account:oauth-progress", (ev) => {
        const d = ev.data as OAuthProgressEventData | undefined;
        if (!d || (activeFlow && d.flowId !== activeFlow)) return;
        if (
          finished ||
          completedRef.current ||
          !effectActive ||
          unmountedRef.current
        )
          return;
        setStage("verifying");
        setErrorMsg("");
        if (d.email) setVerifyingEmail(d.email);
      });

      offResult = Events.On("omnimail:account:oauth-result", (ev) => {
        const d = ev.data as OAuthResultEventData | undefined;
        if (!d || (activeFlow && d.flowId !== activeFlow)) return;
        if (finished || completedRef.current) return;
        finished = true;
        if (d.ok && d.account) {
          completedRef.current = true;
          const acc = d.account;
          void latestRef.current.workspace
            .refreshProfilesAndAccounts()
            .catch(() => undefined)
            .then(() => {
              const cur = latestRef.current;
              cur.trackOAuthInitialSync({
                accountId: acc.id,
                provider,
                accountName: acc.name,
                email: acc.email,
              });
              if (unmountedRef.current) return;
              cur.workspace.setOverlay({ type: "none" });
              if (cur.workspace.screen === "onboarding") {
                cur.workspace.setScreen("mail");
              }
            });
          return;
        }
        if (!effectActive || unmountedRef.current) return;
        setFlowId("");
        setAuthUrl("");
        setVerifyingEmail("");
        setStage("incomplete");
        setErrorMsg(
          d.errorMessage || translateNow("onboarding.oauthCancelledFallback"),
        );
      });
    }

    return () => {
      effectActive = false;
      window.clearTimeout(startTimer);
      offProgress();
      offResult();
      if (activeFlow && !finished && !completedRef.current) {
        void accountApi.cancelOAuthFlow(activeFlow);
      }
    };
  }, [provider, retryTick]);

  const leaveTo = (ov: OverlayModal) => {
    if (flowId && !completedRef.current)
      void accountApi.cancelOAuthFlow(flowId);
    workspace.setOverlay(ov);
  };

  const triggerRetry = () => {
    if (completedRef.current) return;
    setRetryTick((n) => n + 1);
  };

  return {
    authUrl,
    stage,
    verifyingEmail,
    errorMsg,
    isCompleted: () => completedRef.current,
    leaveTo,
    triggerRetry,
  };
}
