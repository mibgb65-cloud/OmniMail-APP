import { useI18n } from "../../i18n";
import { museMailApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { MUSE_OFFICIAL_GUIDE_URL } from "../../types/muse";
import { isNonWindowsDesktop } from "../../utils/platform";
import { AsyncActionButton } from "../common/AsyncActionButton";
import { Icon } from "../common/Icon";
import { MuseConnectForm } from "./MuseConnectForm";
import { PreparationGuideCard } from "./ProbeReportList";
import {
  ProviderConnectShell,
  ProviderSummaryCard,
} from "./ProviderConnectShell";
import { useMuseLoginAutoFlow } from "./useMuseLoginAutoFlow";

export function MuseConnectModal({
  restoreTaskId,
}: {
  restoreTaskId?: string;
} = {}) {
  const { workspace, museStore, connectStore, updateStore } = useApp();
  const { t } = useI18n();
  const isNonWindows = isNonWindowsDesktop(updateStore.buildInfo.platform);

  const restored = restoreTaskId
    ? connectStore.getTask(restoreTaskId)
    : undefined;
  const restoredDraft =
    restored?.draft?.kind === "muse" ? restored.draft : undefined;
  const flow = useMuseLoginAutoFlow(museStore.status, restoredDraft);

  const steps = [t("muse.prepStep1"), t("muse.prepStep2"), t("muse.prepStep3")];

  const cleanupUnboundAndClose = (backToPicker: boolean) => {
    if (flow.busy) return;
    flow.markAborted();
    if (
      !museStore.status.bound &&
      (flow.loginStage !== "idle" || flow.verifiedEmail)
    ) {
      void museMailApi.disconnect();
    }
    workspace.setOverlay(
      backToPicker ? { type: "add-account" } : { type: "none" },
    );
  };

  const canSubmit =
    !isNonWindows &&
    (Boolean(flow.verifiedEmail) || flow.loginStage === "login_open");

  const handlePrimaryAction = () => {
    if (!canSubmit || flow.verifyLockRef.current) return;
    flow.markAborted();
    connectStore.startMuseConnect({
      replaceTaskId: restoreTaskId,
      loginStage: flow.loginStage,
      verifiedEmail: flow.verifiedEmail,
      accountName: flow.accountName,
    });
    workspace.setOverlay({ type: "none" });
    if (workspace.screen === "onboarding") {
      workspace.setScreen("mail");
    }
  };

  return (
    <ProviderConnectShell
      heading={t("muse.connectHeading")}
      onClose={() => cleanupUnboundAndClose(false)}
      onBack={() => cleanupUnboundAndClose(true)}
      backDisabled={flow.busy}
      footerNote={t("muse.footerNote")}
      primaryAction={
        <AsyncActionButton
          className="pcm-btn-connect"
          status={flow.actionStatus}
          disabled={!canSubmit || flow.openingLogin}
          idleIcon="check"
          idleLabel={
            flow.verifiedEmail
              ? t("muse.confirmBindBtn")
              : t("muse.verifyAndConnectBtn")
          }
          loadingLabel={t("muse.verifyingBtn")}
          successLabel={t("muse.bindingSuccessBtn")}
          errorLabel={t("muse.verifyRetryBtn")}
          onClick={handlePrimaryAction}
        />
      }
    >
      <ProviderSummaryCard
        provider="muse"
        name={t("muse.providerName")}
        domainHint={t("muse.providerDomain")}
        pillLabel={
          isNonWindows ? t("muse.macWindowsOnlySub") : t("muse.summaryPill")
        }
      />

      {isNonWindows && (
        <div
          className="settings-card"
          style={{
            flexDirection: "row",
            alignItems: "center",
            gap: 8,
            padding: "9px 12px",
            background: "var(--status-warning-bg)",
            color: "var(--status-warning)",
            fontSize: 12.5,
          }}
        >
          <Icon name="alertCircle" size={15} />
          <span>{t("muse.macWindowsOnlyBanner")}</span>
        </div>
      )}

      <div className="pcm-columns">
        <PreparationGuideCard
          provider="muse"
          steps={steps}
          officialGuideUrl={MUSE_OFFICIAL_GUIDE_URL}
          footnoteText={t("muse.prepFootnote")}
        />

        <MuseConnectForm
          loginStage={flow.loginStage}
          verifiedEmail={flow.verifiedEmail}
          accountName={flow.accountName}
          openingLogin={flow.openingLogin}
          busy={flow.busy}
          error={flow.error}
          onAccountNameChange={(val) => {
            flow.setAccountName(val);
            if (flow.actionStatus === "error") flow.setActionStatus("idle");
          }}
          onOpenLoginWindow={() => void flow.openLoginWindow()}
        />
      </div>
    </ProviderConnectShell>
  );
}
