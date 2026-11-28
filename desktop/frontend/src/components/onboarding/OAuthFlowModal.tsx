import { Events } from "@wailsio/runtime";
import { useEffect, useRef, useState } from "react";
import { findProviderCatalogItem } from "../../data/providers";
import { localizeProviderPreset, t as translateNow, useI18n } from "../../i18n";
import { accountApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { openSafeExternalUrl } from "../../state/desktopActions";
import { isWailsDesktop } from "../../state/storageHelpers";
import type { ProviderId } from "../../types/account";
import type { OverlayModal } from "../../types/ui";
import { Icon } from "../common/Icon";
import { OAuthStatusColumn } from "./OAuthStatusColumn";
import { PreparationGuideCard } from "./ProbeReportList";
import {
  ProviderConnectShell,
  ProviderSummaryCard,
} from "./ProviderConnectShell";

interface OAuthResultEventData {
  flowId?: string;
  ok?: boolean;
  account?: { id: string; name: string; email: string };
  errorMessage?: string;
}

export function OAuthFlowModal({
  provider,
  stage: initialStage,
}: {
  provider: ProviderId;
  stage: "waiting" | "incomplete";
}) {
  const { workspace, connectStore, toastStore } = useApp();
  const { lang, t } = useI18n();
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

  const meta = localizeProviderPreset(findProviderCatalogItem(provider), lang);
  const [flowId, setFlowId] = useState("");
  const [authUrl, setAuthUrl] = useState("");
  const [stage, setStage] = useState<"waiting" | "incomplete">(initialStage);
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
          setStage("waiting");
          setErrorMsg("");
        })
        .catch((err) => {
          if (isStale()) return;
          setStage("incomplete");
          setErrorMsg(parseBackendError(err).message);
        });
    }, 20);

    let off: () => void = () => {};
    if (isWailsDesktop()) {
      off = Events.On("omnimail:account:oauth-result", (ev) => {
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
        setStage("incomplete");
        setErrorMsg(
          d.errorMessage || translateNow("onboarding.oauthCancelledFallback"),
        );
      });
    }

    return () => {
      effectActive = false;
      window.clearTimeout(startTimer);
      off();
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

  return (
    <ProviderConnectShell
      heading={t("onboarding.connectHeading", { provider: meta.name })}
      onClose={() => leaveTo({ type: "none" })}
      onBack={() => leaveTo({ type: "add-account" })}
      primaryAction={
        <button
          type="button"
          className="btn btn-primary pcm-btn-connect"
          onClick={() => {
            if (completedRef.current) return;
            if (authUrl) void openSafeExternalUrl(authUrl);
            else setRetryTick((n) => n + 1);
          }}
        >
          <Icon name="external" size={14} />
          <span>{t("onboarding.reopenBrowser")}</span>
        </button>
      }
    >
      <ProviderSummaryCard
        provider={provider}
        name={meta.name}
        domainHint={meta.domainHint}
        mode="oauth"
      />
      <div className="pcm-columns">
        <PreparationGuideCard
          provider={provider}
          steps={meta.oauthSteps ?? meta.steps}
          officialGuideUrl={meta.officialGuideUrl}
        />
        <OAuthStatusColumn
          provider={provider}
          stage={stage}
          authUrl={authUrl}
          errorMsg={errorMsg}
          onSwitchAppPassword={() =>
            leaveTo({ type: "provider-guide", provider })
          }
          onOpenOAuthSettings={() =>
            leaveTo({ type: "settings", tab: "accounts" })
          }
          onCopyLink={() => {
            void navigator.clipboard?.writeText(authUrl);
            toastStore.pushToast({
              tone: "info",
              title: t("toasts.copiedAuthUrl"),
            });
          }}
        />
      </div>
    </ProviderConnectShell>
  );
}
