import { useState } from "react";
import { TestOmniTools } from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { resolvePreferredCliEngine } from "../../../state/agentTurnMerge";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { Button } from "../../ui/button";
import { AgentLogo } from "../AgentLogo";
import "./omni.css";

export function OmniSetup() {
  const { workspace } = useApp();
  const { t } = useI18n();
  return (
    <section className="omni-card">
      <div className="row">
        <AgentLogo engine="omni" />
        <strong>Omni AI</strong>
      </div>
      <span>{t("omni.setup")}</span>
      <Button
        size="sm"
        onClick={() =>
          workspace.setOverlay({
            type: "settings",
            tab: "ai",
            aiSection: "model",
          })
        }
      >
        {t("omni.enable")}
      </Button>
    </section>
  );
}

export function OmniEngine() {
  const { agentStore, toastStore, workspace } = useApp();
  const { t } = useI18n();
  const [busy, setBusy] = useState(false);
  const state = agentStore.engines.find((x) => x.id === "omni");
  const mode = state?.toolMode;
  const check = async () => {
    setBusy(true);
    try {
      await TestOmniTools();
      await agentStore.refreshProbe();
    } catch (e) {
      toastStore.pushToast({
        tone: "warning",
        title: parseBackendError(e).message,
      });
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="settings-card">
      <div className="settings-row settings-section-head">
        <h3 className="settings-section-title">Omni AI</h3>
        {resolvePreferredCliEngine(workspace.settings, agentStore.engines) ===
        "omni" ? (
          <span className="text-xs text-muted">{t("omni.current")}</span>
        ) : (
          <Button
            size="sm"
            variant="secondary"
            onClick={() => void agentStore.setDefaultCliEngine("omni")}
          >
            {t("omni.prefer")}
          </Button>
        )}
      </div>
      <span>
        {state?.ready
          ? workspace.settings.aiModel +
            " · " +
            t(
              mode === "tools"
                ? "omni.tools"
                : mode === "text"
                  ? "omni.text"
                  : "omni.unknown",
            )
          : t("omni.setup")}
      </span>
      {state?.ready && (
        <span className="text-xs text-muted">{t("omni.scope")}</span>
      )}
      {state?.ready && isWailsDesktop() && (
        <div className="omni-actions">
          <Button size="sm" variant="secondary" disabled={busy} onClick={check}>
            {t(busy ? "omni.testing" : "omni.test")}
          </Button>
          <span className="text-xs text-muted">{t("omni.checkHint")}</span>
        </div>
      )}
    </section>
  );
}
