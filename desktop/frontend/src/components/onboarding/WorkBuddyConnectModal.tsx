import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import {
  parseBackendError,
  workBuddyMailApi,
  type ParsedBackendError,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import {
  deriveConnectModalState,
  WORKBUDDY_OFFICIAL_GUIDE_URL,
  type WorkBuddyAuthStage,
  type WorkBuddyMailboxStatus,
} from "../../types/workbuddy";
import { AsyncActionButton } from "../common/AsyncActionButton";
import { PreparationGuideCard } from "./ProbeReportList";
import {
  ProviderConnectShell,
  ProviderSummaryCard,
} from "./ProviderConnectShell";
import { WorkBuddyConnectForm } from "./WorkBuddyConnectForm";

export function WorkBuddyConnectModal(props: { restoreTaskId?: string } = {}) {
  const { restoreTaskId } = props;
  const { workspace, connectStore } = useApp();
  const { t } = useI18n();

  const rawDraft = restoreTaskId
    ? connectStore.getTask(restoreTaskId)?.draft
    : undefined;
  const restored = rawDraft?.kind === "workbuddy" ? rawDraft : undefined;

  const [flowId, setFlowId] = useState(() => restored?.flowId ?? "");
  const [stage, setStage] = useState<WorkBuddyAuthStage>(() =>
    restored?.detectedEmail ? "authorized" : "idle",
  );
  const [mailboxStatus, setMailboxStatus] = useState<WorkBuddyMailboxStatus>(
    () => restored?.mailboxStatus ?? "not_bound",
  );
  const [detectedEmail, setDetectedEmail] = useState(
    () => restored?.detectedEmail ?? "",
  );
  const [accountName, setAccountName] = useState(
    () => restored?.accountName ?? t("workbuddy.defaultAccountName"),
  );
  const [startingAuth, setStartingAuth] = useState(false);
  const [retryMode, setRetryMode] = useState(() => Boolean(restored));
  const [error, setError] = useState<ParsedBackendError | null>(() =>
    restored?.errorMessage
      ? {
          code: restored.errorCode || "ERR_WB_GATEWAY_FAILED",
          message: restored.errorMessage,
        }
      : null,
  );
  const steps = [
    t("workbuddy.prepStep1"),
    t("workbuddy.prepStep2"),
    t("workbuddy.prepStep3"),
  ];

  useEffect(() => {
    if (stage !== "polling" || !flowId) return;
    let alive = true;
    const timer = window.setInterval(() => {
      void workBuddyMailApi
        .pollAuthStatus(flowId)
        .then((res) => {
          if (!alive || res.stage === "polling") return;
          setStage(res.stage);
          setMailboxStatus(res.mailboxStatus);
          if (res.stage === "authorized") {
            setDetectedEmail(res.email);
            setError(null);
          } else if (res.stage === "error" || res.stage === "timeout") {
            const fb = `[${res.errorCode || "ERR_WB_GATEWAY_FAILED"}]`;
            setError(parseBackendError(res.errorMessage || fb));
          }
        })
        .catch((err) => {
          if (!alive) return;
          setStage("error");
          setError(parseBackendError(err));
        });
    }, 800);
    return () => {
      alive = false;
      window.clearInterval(timer);
    };
  }, [flowId, stage]);

  const closeModal = (backToPicker: boolean) => {
    if (flowId && stage === "polling") void workBuddyMailApi.cancelAuth(flowId);
    workspace.setOverlay(
      backToPicker ? { type: "add-account" } : { type: "none" },
    );
  };

  const handleStartAuth = async () => {
    setStartingAuth(true);
    setError(null);
    setDetectedEmail("");
    setRetryMode(false);
    try {
      const started = await workBuddyMailApi.startAuth();
      setFlowId(started.flowId);
      setStage("polling");
    } catch (err) {
      setStage("error");
      setError(parseBackendError(err));
    } finally {
      setStartingAuth(false);
    }
  };

  const handleCancelAuth = async () => {
    if (flowId) await workBuddyMailApi.cancelAuth(flowId);
    setStage("idle");
    setFlowId("");
  };

  const handleCompleteConnect = () => {
    if (!flowId) return;
    connectStore.startWorkBuddyConnect({
      replaceTaskId: restoreTaskId,
      flowId,
      detectedEmail,
      accountName,
      mailboxStatus,
    });
    workspace.setOverlay({ type: "none" });
    if (workspace.screen === "onboarding") workspace.setScreen("mail");
  };

  const { canSubmit } = deriveConnectModalState({
    stage,
    detectedEmail,
    busy: false,
  });

  return (
    <ProviderConnectShell
      heading={t("workbuddy.connectHeading")}
      onClose={() => closeModal(false)}
      onBack={() => closeModal(true)}
      backDisabled={false}
      footerNote={t("workbuddy.footerNote")}
      primaryAction={
        <AsyncActionButton
          className="pcm-btn-connect"
          status={retryMode ? "error" : "idle"}
          disabled={!canSubmit || startingAuth}
          idleIcon="check"
          idleLabel={t("workbuddy.completeConnectBtn")}
          loadingLabel={t("workbuddy.connectingBtn")}
          successLabel={t("workbuddy.connectedBtn")}
          errorLabel={t("workbuddy.retryConnectBtn")}
          onClick={handleCompleteConnect}
        />
      }
    >
      <ProviderSummaryCard
        provider="workbuddy"
        name={t("workbuddy.providerName")}
        domainHint={t("workbuddy.providerDomain")}
        pillLabel={t("workbuddy.summaryPill")}
      />
      <div className="pcm-columns">
        <PreparationGuideCard
          provider="workbuddy"
          steps={steps}
          officialGuideUrl={WORKBUDDY_OFFICIAL_GUIDE_URL}
          footnoteText={t("workbuddy.prepFootnote")}
        />
        <WorkBuddyConnectForm
          stage={stage}
          mailboxStatus={mailboxStatus}
          detectedEmail={detectedEmail}
          accountName={accountName}
          startingAuth={startingAuth}
          busy={false}
          error={error}
          onAccountNameChange={(val) => {
            setAccountName(val);
            setRetryMode(false);
          }}
          onStartAuth={() => void handleStartAuth()}
          onCancelAuth={() => void handleCancelAuth()}
        />
      </div>
    </ProviderConnectShell>
  );
}
