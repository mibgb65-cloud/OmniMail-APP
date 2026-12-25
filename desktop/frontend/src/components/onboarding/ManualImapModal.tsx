import { useState } from "react";
import { useI18n } from "../../i18n";
import {
  validProxyDraft,
  type AccountProxy,
} from "../../services/accountProxyApi";
import { useApp } from "../../state/AppContext";
import { AsyncActionButton } from "../common/AsyncActionButton";
import { Checkbox } from "../common/Checkbox";
import { HandshakeSteps } from "../common/HandshakeSteps";
import { SidebarLivePreviewCard } from "./AccountNamingWidgets";
import { ManualImapInputs } from "./ManualImapInputs";
import { PreparationGuideCard } from "./ProbeReportList";
import { ProviderConnectShell } from "./ProviderConnectShell";
import { needsProxyAction, ProxyProbeActions } from "./ProxyProbeActions";
import { useManualImapController } from "./useManualImapController";

export function ManualImapModal({
  restoreTaskId,
  initialProxy,
}: {
  restoreTaskId?: string;
  initialProxy?: AccountProxy;
} = {}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const c = useManualImapController(restoreTaskId, initialProxy);
  const [proxyOpenSignal, setProxyOpenSignal] = useState(0);

  const formReady =
    validProxyDraft(c.proxy) &&
    c.form.email.includes("@") &&
    Boolean(c.form.imapHost.trim() && c.form.smtpHost.trim());

  return (
    <ProviderConnectShell
      provider={c.detectedProvider}
      domainHint={t("onboarding.manualSummaryDomains")}
      methodLabel={
        c.form.security === "NONE"
          ? t("onboarding.secNoneLabel")
          : c.form.security
      }
      footerNote={
        c.status === "idle" && !c.report
          ? t("onboarding.infoBannerTitle")
          : undefined
      }
      guide={
        <PreparationGuideCard
          steps={[
            t("onboarding.manualPrepStep1"),
            t("onboarding.manualPrepStep2"),
            t("onboarding.manualPrepStep3"),
          ]}
          previewSlot={
            <SidebarLivePreviewCard
              provider={c.detectedProvider}
              displayName={c.form.displayName}
              email={c.form.email}
            />
          }
        />
      }
      heading={t("onboarding.manualHeading")}
      backDisabled={c.status === "loading" || c.status === "success"}
      onClose={() => workspace.setOverlay({ type: "none" })}
      onBack={() => workspace.setOverlay({ type: "add-account" })}
      primaryAction={
        <AsyncActionButton
          className="pcm-btn-connect"
          idleIcon="check"
          status={c.status}
          disabled={!formReady}
          idleLabel={t("onboarding.testAndConnectBtn")}
          loadingLabel={c.stepLabel || t("common.handshakeRunningIdle")}
          successLabel={t("onboarding.manualTestSaveSuccess")}
          errorLabel={t("onboarding.manualTestSaveError")}
          onClick={() => void c.handleSave()}
        />
      }
    >
      <div className="pcm-form-col">
        <ManualImapInputs controller={c} proxyOpenSignal={proxyOpenSignal} />

        {c.detectedCert && (
          <div className="settings-card" style={{ padding: "10px 12px" }}>
            <Checkbox
              checked={c.pinCert}
              onChange={(v) => {
                c.setPinCert(v);
                if (c.status === "error") c.setStatus("idle");
              }}
              ariaLabel={t("onboarding.pinCertAria")}
            >
              {t("onboarding.pinCertLabel", {
                fp: c.detectedCert.slice(0, 20),
              })}
            </Checkbox>
          </div>
        )}
        {(c.status !== "idle" || c.report) && (
          <HandshakeSteps
            running={c.status === "loading"}
            report={c.report}
            endpointHint={
              c.form.imapHost.trim()
                ? `${c.form.imapHost.trim()}:${c.form.imapPort || "993"}`
                : undefined
            }
            onStepLabelChange={c.setStepLabel}
          />
        )}
        {c.status !== "loading" && c.report && !c.report.ok && (
          <ProxyProbeActions
            onConfigure={
              needsProxyAction(c.report)
                ? () => setProxyOpenSignal((n) => n + 1)
                : undefined
            }
            onOAuth={
              c.detectedProvider === "gmail" &&
              c.report.steps?.find((s) => !s.ok)?.stage === "smtp"
                ? () =>
                    workspace.setOverlay({
                      type: "oauth-flow",
                      provider: "gmail",
                      stage: "waiting",
                      proxy: c.proxy,
                    })
                : undefined
            }
          />
        )}
      </div>
    </ProviderConnectShell>
  );
}
